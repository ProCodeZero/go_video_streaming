# Video Platform

**Brief Description**  
A platform for searching, watching, rating, and managing video content. Users can search videos by genre, popularity, or rating; view video details; manage favorites, watch history, and “Watch Later” lists; rate content; and subscribe to unlock 2K–4K quality playback. Administrators have full access to all user capabilities and additionally manage content (upload, edit, delete), maintain genre taxonomy, and analyze system-wide statistics on users and viewing behavior.

> **Architectural Notes**:
>
> - All inter-service communication follows **database-per-service** + **event-driven choreography via Kafka**
> - **Eventual consistency** applies to metadata updates (≤5s) and analytics (≤1h)
> - **Soft-deleted content is recoverable for 30 days** (UC-10)
> - **Watch history retained for 180 days** (UC-6); **raw viewing logs for 90 days** (UC-14)
> - **Subscription entitlements** are validated via gRPC with local cache fallback (circuit breaker enabled)

## User Use Cases

| Primary Actor | Use Case                                                      |
| ------------- | ------------------------------------------------------------- |
| User          | Search videos (by genre, most viewed, top-rated)              |
| User          | View video information                                        |
| User          | Watch video                                                   |
| User          | Rate/unrate video                                             |
| User          | Add/remove from Favorites                                     |
| User          | View watch history                                            |
| User          | Add/remove from Watch Later                                   |
| User          | Manage subscription (unlock 2K–4K quality)                    |
| Administrator | All user use cases (UC-1 through UC-8)                        |
| Administrator | Upload video                                                  |
| Administrator | Remove video                                                  |
| Administrator | Edit video information                                        |
| Administrator | Add / remove / change video genres                            |
| Administrator | View overall user statistics (subscription %, activity, etc.) |
| Administrator | View overall viewing statistics (by genre, etc.)              |

---

### **UC-1: Search Videos (by Genre, Most Viewed, Top-Rated)**

| Usage Context             | User searches for videos using filters: genre, sort by views or rating                                                                      |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| Scope                     | Web and mobile app “Video Platform,” search and catalog module                                                                              |
| Primary Actor             | User                                                                                                                                        |
| Precondition              | - User is authenticated<br>- At least one video exists in the database                                                                      |
| Success Guarantees        | - Results displayed within **≤1.5 s**<br>- Filters/sorting applied correctly<br>- Personalized recommendations if no query                  |
| Trigger                   | User enters a query in the search bar or opens the catalog                                                                                  |
| Main Scenario             | Search Videos                                                                                                                               |
| 1                         | User enters a keyword or opens the “Catalog” section                                                                                        |
| 2                         | System displays filters: genres, “Most Viewed,” “Top-Rated”                                                                                 |
| 3                         | User selects filters/sorting options                                                                                                        |
| 4                         | System displays filtered video list with preview, title, and rating                                                                         |
| Extensions                | 2.1. Search without filters                                                                                                                 |
| 1                         | System shows personalized recommendations based on watch history (eventually consistent, ≤5s delay)                                         |
| Exceptions                | 4.1. E-1. No results                                                                                                                        |
| 1                         | System displays: “No videos found. Try adjusting your query or filters” + suggestions                                                       |
| Technology & Data Changes | - Metadata indexed in **Elasticsearch** (CQRS read model)<br>- Caching of popular queries<br>- Search queries logged to Kafka for analytics |

### Functional Requirements

| User.Search     | Search and filter video content                                                                                     |
| --------------- | ------------------------------------------------------------------------------------------------------------------- |
| .Authentication | System shall require user authentication before allowing access to search functionality                             |
| .Filters        | System shall support filtering by genre, sorting by “Most Viewed,” and “Top-Rated”                                  |
| .Speed          | System shall display search results within **≤1.5 seconds** under stable network conditions                         |
| .Relevance      | System shall generate personalized recommendations when no explicit query is entered, based on user’s watch history |
| .EmptyResults   | If no videos match the query/filters, system shall display: “No videos found. Try adjusting your query or filters”  |

---

### **UC-2: View Video Information**

| Usage Context             | User wants to see detailed metadata about a specific video before or after watching it                                                  |
| ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| Scope                     | Web and mobile app “Video Platform,” video detail page                                                                                  |
| Primary Actor             | User                                                                                                                                    |
| Precondition              | - User is authenticated<br>- The video exists and is accessible                                                                         |
| Success Guarantees        | - Full video metadata is displayed instantly<br>- Related videos and creator info are shown                                             |
| Trigger                   | User clicks on a video thumbnail or title                                                                                               |
| Main Scenario             | View Video Information                                                                                                                  |
| 1                         | User selects a video from search results, a list, or a recommendation                                                                   |
| 2                         | System loads and displays the video detail page                                                                                         |
| 3                         | Page shows: title, description, duration, release date, genre(s), rating, creator, number of views                                      |
| 4                         | System also displays related videos and a “Watch” button                                                                                |
| Extensions                | 3.1. Creator profile                                                                                                                    |
| 1                         | User can click on the creator’s name to view their public profile and other videos                                                      |
| Exceptions                | 2.1. E-1. Video not found                                                                                                               |
| 1                         | System displays: “This video is no longer available”                                                                                    |
| Technology & Data Changes | - API served by **catalog-service** (PostgreSQL write model + Elasticsearch read model)<br>- Related content from recommendation engine |

### Functional Requirements

| User.VideoInfo  | View detailed metadata about a video                                                                                 |
| --------------- | -------------------------------------------------------------------------------------------------------------------- |
| .Access         | System shall display full video details (title, description, duration, genre, rating, views, creator) upon selection |
| .RelatedContent | System shall show a list of related or recommended videos on the detail page                                         |
| .CreatorLink    | System shall allow the user to navigate to the creator’s public profile from the video detail page                   |
| .NotFound       | If the requested video does not exist or is unavailable, system shall display: “This video is no longer available”   |

---

### **UC-3: Watch Video**

| Usage Context             | User plays a video and controls playback                                                                                                                       |
| ------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Scope                     | Web and mobile app “Video Platform,” video player module                                                                                                       |
| Primary Actor             | User                                                                                                                                                           |
| Precondition              | - User is authenticated<br>- The video exists and is accessible                                                                                                |
| Success Guarantees        | - Video starts playing within **2 seconds** of request<br>- Playback is smooth with adaptive bitrate<br>- With active subscription, 2K/4K quality is available |
| Trigger                   | User clicks the “Play” or “Watch” button on a video                                                                                                            |
| Main Scenario             | Watch Video                                                                                                                                                    |
| 1                         | User initiates playback                                                                                                                                        |
| 2                         | System validates entitlement via **gRPC to user-service** (with circuit breaker + local cache fallback)                                                        |
| 3                         | System loads the video player and begins streaming from CDN                                                                                                    |
| 4                         | User can control: play/pause, volume, fullscreen, quality selection, subtitles                                                                                 |
| 5                         | System saves the current playback position to **history-service**                                                                                              |
| Extensions                | 3.1. Quality selection                                                                                                                                         |
| 1                         | If the user has an active subscription, quality options include 2K and 4K                                                                                      |
| Exceptions                | 2.1. E-1. Playback error                                                                                                                                       |
| 1                         | System displays: “We’re having trouble playing this video. Please try again later.”                                                                            |
| Technology & Data Changes | - Adaptive bitrate streaming (HLS/DASH)<br>- Integration with CDN<br>- Playback session logged to Kafka (`playback_started.v1`)                                |

### Functional Requirements

| User.Playback      | Watch and control video playback                                                                                                                   |
| ------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| .StartLatency      | System shall begin video playback within **2 seconds** of user request under stable connectivity                                                   |
| .AdaptiveStreaming | System shall use adaptive bitrate streaming to ensure smooth playback across varying network conditions                                            |
| .QualitySelection  | System shall display quality options (e.g., 360p, 720p, 1080p, 2K, 4K); 2K/4K options shall be enabled only if the user has an active subscription |
| .PlaybackControls  | System shall provide standard controls: play/pause, volume, fullscreen, subtitles, and seek bar                                                    |
| .ProgressTracking  | System shall automatically save the user’s playback position for resumption later                                                                  |
| .ErrorHandling     | On playback failure, system shall display: “We’re having trouble playing this video. Please try again later.”                                      |

---

### **UC-4: Rate/Unrate Video**

| Usage Context             | User provides or removes a star rating for a video                                                                              |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| Scope                     | Web and mobile app “Video Platform,” video detail and player pages                                                              |
| Primary Actor             | User                                                                                                                            |
| Precondition              | - User is authenticated<br>- The video exists and is accessible                                                                 |
| Success Guarantees        | - Rating is saved and reflected in the video’s average rating **within ≤3s**<br>- User’s previous rating is replaced if changed |
| Trigger                   | User clicks on the star rating widget                                                                                           |
| Main Scenario             | Rate/Unrate Video                                                                                                               |
| 1                         | On the video detail page or player, user sees a 5-star rating widget                                                            |
| 2                         | User clicks on a star (1 to 5) to submit a rating                                                                               |
| 3                         | System saves the rating in **interaction-service** and publishes `rating_submitted.v1` to Kafka                                 |
| 4                         | **catalog-service** consumes event and updates average rating (eventual consistency ≤3s)                                        |
| 5                         | The widget visually confirms the user’s selection                                                                               |
| Extensions                | 2.1. Unrate                                                                                                                     |
| 1                         | If the user clicks on the same star they previously selected, the system removes their rating                                   |
| Exceptions                | 2.1. E-1. Rating not saved                                                                                                      |
| 1                         | System displays a subtle error toast: “Failed to save your rating. Please check your connection.”                               |
| Technology & Data Changes | - Rating stored in **interaction-service** (PostgreSQL)<br>- Event-driven update to catalog via Kafka                           |

### Functional Requirements

| User.Rating  | Rate or unrate a video                                                                                                          |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------- |
| .RatingInput | System shall allow the user to assign a star rating from 1 to 5 on any accessible video                                         |
| .Unrate      | System shall allow the user to remove their rating by re-selecting the same star value                                          |
| .Persistence | System shall save the rating immediately and update the video’s average rating in real time                                     |
| .Feedback    | System shall visually confirm the selected rating (e.g., filled stars)                                                          |
| .Failure     | If rating fails to save, system shall display a subtle error toast: “Failed to save your rating. Please check your connection.” |

---

### **UC-5: Add/Remove from Favorites**

| Usage Context             | User adds a video to their personal “Favorites” list or removes it                                             |
| ------------------------- | -------------------------------------------------------------------------------------------------------------- |
| Scope                     | Web and mobile app “Video Platform,” video detail and player pages                                             |
| Primary Actor             | User                                                                                                           |
| Precondition              | - User is authenticated                                                                                        |
| Success Guarantees        | - The video is added to/removes from the “Favorites” list instantly<br>- UI button state updates immediately   |
| Trigger                   | User clicks the “Add to Favorites” button (heart icon)                                                         |
| Main Scenario             | Add/Remove from Favorites                                                                                      |
| 1                         | User is on the video detail page or player                                                                     |
| 2                         | User clicks the “Favorites” button                                                                             |
| 3                         | System updates **interaction-service** and publishes `favorite_toggled.v1` to Kafka                            |
| 4                         | The button changes state (e.g., filled heart) to confirm                                                       |
| Extensions                | 2.1. Remove from Favorites                                                                                     |
| 1                         | If the video is already in “Favorites,” clicking the button removes it and the icon reverts to its empty state |
| Exceptions                | 2.1. E-1. Action failed                                                                                        |
| 1                         | System displays a toast: “Could not update your Favorites. Please try again.”                                  |
| Technology & Data Changes | - Favorites stored in **interaction-service** (PostgreSQL)<br>- Optimistic UI updates                          |

### Functional Requirements

| User.Favorites       | Manage “Favorites” list                                                                                       |
| -------------------- | ------------------------------------------------------------------------------------------------------------- |
| .AddToFavorites      | System shall allow the user to add any video to their “Favorites” list via a single action (e.g., heart icon) |
| .RemoveFromFavorites | System shall allow removal by re-clicking the same control                                                    |
| .UIState             | System shall update the favorites button state instantly (e.g., filled vs. outlined heart)                    |
| .Sync                | Favorites list shall be synchronized across all user devices                                                  |
| .Error               | On failure, system shall display: “Could not update your Favorites. Please try again.”                        |

---

### **UC-6: View Watch History**

| Usage Context             | User reviews a chronological list of videos they have watched                                                                                         |
| ------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| Scope                     | Web and mobile app “Video Platform,” user profile section                                                                                             |
| Primary Actor             | User                                                                                                                                                  |
| Precondition              | - User is authenticated                                                                                                                               |
| Success Guarantees        | - Full watch history is loaded and displayed in reverse chronological order<br>- Each entry shows video thumbnail, title, and timestamp of last watch |
| Trigger                   | User navigates to the “History” section in their profile                                                                                              |
| Main Scenario             | View Watch History                                                                                                                                    |
| 1                         | User opens their profile menu and selects “History”                                                                                                   |
| 2                         | System retrieves and displays the user’s watch history from **history-service**                                                                       |
| 3                         | List is sorted with the most recently watched video at the top                                                                                        |
| 4                         | User can click any entry to re-watch the video                                                                                                        |
| Extensions                | 3.1. Clear history                                                                                                                                    |
| 1                         | User can choose to clear their entire watch history                                                                                                   |
| Exceptions                | 2.1. E-1. No history                                                                                                                                  |
| 1                         | System displays: “Your watch history is empty.”                                                                                                       |
| Technology & Data Changes | - Stored in **Cassandra** with **TTL = 180 days**<br>- Efficient pagination for large histories                                                       |

### Functional Requirements

| User.History  | View watch history                                                                    |
| ------------- | ------------------------------------------------------------------------------------- |
| .Chronology   | System shall display watch history in reverse chronological order (most recent first) |
| .Content      | Each entry shall include video thumbnail, title, and timestamp of last viewed session |
| .Navigation   | System shall allow the user to re-watch any video directly from the history list      |
| .ClearHistory | System shall provide an option to clear the entire watch history                      |
| .EmptyState   | If no history exists, system shall display: “Your watch history is empty.”            |
| .Retention    | System shall retain watch history for up to **180 days** unless manually cleared      |

---

### **UC-7: Add/Remove from Watch Later**

| Usage Context             | User saves a video to a “Watch Later” list for future viewing or removes it                                    |
| ------------------------- | -------------------------------------------------------------------------------------------------------------- |
| Scope                     | Web and mobile app “Video Platform,” video detail and player pages                                             |
| Primary Actor             | User                                                                                                           |
| Precondition              | - User is authenticated                                                                                        |
| Success Guarantees        | - The video is added to/removes from the “Watch Later” list instantly<br>- UI button state updates immediately |
| Trigger                   | User clicks the “Add to Watch Later” button (clock icon)                                                       |
| Main Scenario             | Add/Remove from Watch Later                                                                                    |
| 1                         | User is on the video detail page or player                                                                     |
| 2                         | User clicks the “Watch Later” button                                                                           |
| 3                         | System updates **interaction-service** and publishes `watch_later_toggled.v1` to Kafka                         |
| 4                         | The button changes state to confirm                                                                            |
| Extensions                | 2.1. Remove from Watch Later                                                                                   |
| 1                         | If the video is already in the list, clicking the button removes it                                            |
| Exceptions                | 2.1. E-1. Action failed                                                                                        |
| 1                         | System displays a toast: “Could not update your Watch Later list. Please try again.”                           |
| Technology & Data Changes | - “Watch Later” list stored in **interaction-service** (PostgreSQL)<br>- Deduplication against watch history   |

### Functional Requirements

| User.WatchLater       | Manage “Watch Later” list                                                                                    |
| --------------------- | ------------------------------------------------------------------------------------------------------------ |
| .AddToWatchLater      | System shall allow the user to save any video to a “Watch Later” list via a single action (e.g., clock icon) |
| .RemoveFromWatchLater | System shall allow removal by re-clicking the same control                                                   |
| .UIState              | System shall update the button state instantly to reflect current list membership                            |
| .Deduplication        | System shall prevent duplicate entries in the “Watch Later” list                                             |
| .Error                | On failure, system shall display: “Could not update your Watch Later list. Please try again.”                |

---

### **UC-8: Manage Subscription (Unlock 2K–4K Quality)**

| Usage Context             | User manages their subscription to enable high-quality (2K–4K) video playback                                          |
| ------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| Scope                     | Web and mobile app “Video Platform,” account and billing section                                                       |
| Primary Actor             | User                                                                                                                   |
| Precondition              | - User is authenticated                                                                                                |
| Success Guarantees        | - After successful subscription, 2K/4K quality options appear in the player<br>- Billing info securely processed       |
| Trigger                   | User navigates to the “Subscription” or “Premium” section                                                              |
| Main Scenario             | Manage Subscription                                                                                                    |
| 1                         | User opens the subscription management page                                                                            |
| 2                         | System displays subscription plans and current status                                                                  |
| 3                         | User selects a plan and completes payment via Stripe                                                                   |
| 4                         | **user-service** activates subscription and publishes `user_subscribed.v1` to Kafka                                    |
| 5                         | **playback-service** caches entitlement (`max_resolution_allowed`) for real-time validation                            |
| Extensions                | 3.1. Cancel subscription                                                                                               |
| 1                         | User can cancel their subscription; service remains active until end of paid period                                    |
| Exceptions                | 3.1. E-1. Payment failed                                                                                               |
| 1                         | System displays: “Your payment was not successful. Please try another payment method.”                                 |
| Technology & Data Changes | - Integration with Stripe<br>- Entitlement cached in **playback-service** with TTL=5m<br>- Event-driven sync via Kafka |

### Functional Requirements

| User.Subscription  | Manage subscription for premium features                                                                       |
| ------------------ | -------------------------------------------------------------------------------------------------------------- |
| .AccessControl     | System shall restrict 2K/4K playback quality to users with an active subscription                              |
| .PlanDisplay       | System shall clearly display available subscription plans, pricing, and current status                         |
| .PaymentProcessing | System shall integrate with a secure payment gateway (e.g., Stripe, PayPal) and process payments reliably      |
| .Activation        | Upon successful payment, system shall immediately unlock premium features without requiring app restart        |
| .Cancellation      | System shall allow users to cancel subscriptions; service remains active until the end of the paid period      |
| .PaymentFailure    | On failed payment, system shall display: “Your payment was not successful. Please try another payment method.” |
| .EntitlementSync   | System shall sync subscription status across all user sessions in real time                                    |

---

## Administrator Use Cases

### System-wide administrator functional requirements

| Admin.Access | System-wide access and permissions                                                                                           |
| ------------ | ---------------------------------------------------------------------------------------------------------------------------- |
| .UserMode    | Administrators shall have full access to all user-facing features (UC-1 through UC-8) when operating in user mode            |
| .Isolation   | Admin panel interface shall be visually and functionally isolated from the standard user application                         |
| .AuditLog    | System shall log all administrative actions (upload, edit, delete, genre change) with timestamp, admin ID, and target object |
| .Recovery    | System shall retain soft-deleted content for **30 days** to allow recovery in case of error                                  |

### **UC-9: Upload Video**

| Usage Context             | Administrator uploads a new video with metadata for publication on the platform                                                                                          |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Scope                     | Admin panel of “Video Platform,” content management module                                                                                                               |
| Primary Actor             | Administrator                                                                                                                                                            |
| Precondition              | - Administrator is authenticated with admin privileges<br>- Video file meets format (MP4, MOV) and size requirements (≤10 GB)                                            |
| Success Guarantees        | - Real-time upload progress is displayed<br>- After processing, video is searchable and publicly available<br>- Preview thumbnails and adaptive renditions are generated |
| Trigger                   | Administrator clicks “Upload Video” in the admin panel                                                                                                                   |
| Main Scenario             | Upload Video                                                                                                                                                             |
| 1                         | Administrator selects a video file and fills in required meta title, description, genre(s), thumbnail, tags                                                              |
| 2                         | System validates file format, size, and scans for prohibited content                                                                                                     |
| 3                         | System displays a real-time progress bar for upload and transcoding                                                                                                      |
| 4                         | Upon successful processing, system confirms: “Video successfully published” and assigns a unique ID                                                                      |
| Extensions                | 2.1. Auto-fill metadata                                                                                                                                                  |
| 1                         | System suggests genre, tags, and description based on AI analysis of audio/video content                                                                                 |
| Exceptions                | 2.1. E-1. Invalid file                                                                                                                                                   |
| 1                         | System displays error: “Unsupported format or size. Allowed: MP4/MOV up to 10 GB.”                                                                                       |
| Technology & Data Changes | - Chunked/resumable upload support<br>- Integration with automated moderation service<br>- Storage of source + multiple transcoded versions in CDN                       |

### Functional Requirements

| Admin.Content   | Manage video content (upload, edit, delete)                                                                                                                        |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| .Authentication | System shall require administrator authentication with valid admin privileges before allowing access to content management functions                               |
| .Upload         | System shall allow administrators to upload video files in MP4 or MOV format, up to 10 GB in size, with associated metadata (title, description, genre, thumbnail) |
| .Validation     | System shall validate file format, size, and scan for prohibited content before initiating upload                                                                  |
| .Progress       | System shall display real-time progress of upload and transcoding, including estimated time to completion                                                          |
| .ErrorHandling  | On upload or edit failure, system shall display a clear error message specifying the cause (e.g., “File too large,” “Invalid genre”)                               |

---

### **UC-10: Remove Video**

| Usage Context             | Administrator permanently deletes a video from the platform                                                                                                               |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Scope                     | Admin panel, content management module                                                                                                                                    |
| Primary Actor             | Administrator                                                                                                                                                             |
| Precondition              | - Administrator is authenticated with admin privileges<br>- The selected video exists in the system                                                                       |
| Success Guarantees        | - Video is immediately removed from public catalog and search results<br>- All associated metadata, ratings, and watch records are archived or anonymized per data policy |
| Trigger                   | Administrator selects a video and chooses “Delete”                                                                                                                        |
| Main Scenario             | Remove Video                                                                                                                                                              |
| 1                         | Administrator navigates to the video library and selects a video                                                                                                          |
| 2                         | Administrator clicks “Delete” and confirms the action in a modal dialog                                                                                                   |
| 3                         | System performs **soft-delete** in **content-management-service** and publishes `video_deleted.v1` to Kafka                                                               |
| 4                         | **catalog-service**, **interaction-service**, and **history-service** consume event and anonymize/archive data                                                            |
| 5                         | System logs the deletion event with admin ID, timestamp, and video ID                                                                                                     |
| Extensions                | 2.1. Bulk deletion                                                                                                                                                        |
| 1                         | Administrator can select multiple videos and delete them in one operation                                                                                                 |
| Exceptions                | 2.1. E-1. Deletion failed                                                                                                                                                 |
| 1                         | System displays: “Failed to delete video. Please try again or contact support.”                                                                                           |
| Technology & Data Changes | - **Soft-delete with 30-day recovery window**<br>- Audit trail of all deletions<br>- Event-driven cascade delete                                                          |

### Functional Requirements

| Admin.Content   | Manage video content (upload, edit, delete)                                                                                          |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| .Authentication | System shall require administrator authentication with valid admin privileges before allowing access to content management functions |
| .Delete         | System shall allow permanent deletion of videos, with a mandatory confirmation step to prevent accidental loss                       |
| .BulkOperations | System shall support bulk actions (e.g., delete, edit genre) on multiple selected videos                                             |
| .ErrorHandling  | On upload or edit failure, system shall display a clear error message specifying the cause (e.g., “File too large,” “Invalid genre”) |

---

### **UC-11: Edit Video Information**

| Usage Context             | Administrator updates metadata of an existing video (title, description, genre, etc.)                                          |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| Scope                     | Admin panel, content management module                                                                                         |
| Primary Actor             | Administrator                                                                                                                  |
| Precondition              | - Administrator is authenticated with admin privileges<br>- The video exists and is accessible                                 |
| Success Guarantees        | - Updated metadata is reflected across all platform views within **5 seconds**<br>- Search index is updated to reflect changes |
| Trigger                   | Administrator opens the video’s edit form                                                                                      |
| Main Scenario             | Edit Video Information                                                                                                         |
| 1                         | Administrator locates the video in the library and opens its detail/edit view                                                  |
| 2                         | Administrator modifies fields: title, description, genre, visibility, thumbnail, etc.                                          |
| 3                         | Administrator saves changes                                                                                                    |
| 4                         | System validates inputs, updates **content-management-service**, and publishes `video_updated.v1` to Kafka                     |
| 5                         | **catalog-service** consumes event and reindexes Elasticsearch (≤5s)                                                           |
| 6                         | System confirms: “Changes saved successfully”                                                                                  |
| Extensions                | 3.1. Reassign genre                                                                                                            |
| 1                         | Administrator can change the video’s genre, which triggers re-indexing in the catalog                                          |
| Exceptions                | 3.1. E-1. Validation error                                                                                                     |
| 1                         | System highlights invalid fields (e.g., empty title) and prevents saving                                                       |
| Technology & Data Changes | - Real-time sync with Elasticsearch via Kafka<br>- Versioning of metadata changes in **content-management-service**            |

### Functional Requirements

| Admin.Content   | Manage video content (upload, edit, delete)                                                                                                  |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| .Authentication | System shall require administrator authentication with valid admin privileges before allowing access to content management functions         |
| .Edit           | System shall allow administrators to modify any video’s metadata (title, description, genre, visibility, etc.) at any time after publication |
| .BulkOperations | System shall support bulk actions (e.g., delete, edit genre) on multiple selected videos                                                     |
| .ErrorHandling  | On upload or edit failure, system shall display a clear error message specifying the cause (e.g., “File too large,” “Invalid genre”)         |

---

### **UC-12: Manage Video Genres**

| Usage Context             | Administrator creates, edits, or deletes video genres used for categorization                                                        |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Scope                     | Admin panel, taxonomy management module                                                                                              |
| Primary Actor             | Administrator                                                                                                                        |
| Precondition              | - Administrator is authenticated with admin privileges                                                                               |
| Success Guarantees        | - Genre changes are instantly applied to the UI and search filters<br>- Existing videos are correctly associated with updated genres |
| Trigger                   | Administrator navigates to “Genre Management”                                                                                        |
| Main Scenario             | Manage Video Genres                                                                                                                  |
| 1                         | Administrator opens the genre management interface                                                                                   |
| 2                         | Administrator performs one of: add new genre, rename existing genre, or delete unused genre                                          |
| 3                         | For deletion: system checks if genre is in use; if so, blocks deletion or offers reassignment                                        |
| 4                         | System saves changes and updates the global genre list                                                                               |
| Extensions                | 2.1. Bulk import                                                                                                                     |
| 1                         | Administrator can upload a CSV file to create multiple genres at once                                                                |
| Exceptions                | 3.1. E-1. Cannot delete in-use genre                                                                                                 |
| 1                         | System displays: “This genre is assigned to X videos. Please reassign them first.”                                                   |
| Technology & Data Changes | - Centralized genre taxonomy stored in **content-management-service**<br>- Cascading update on video records when genre is renamed   |

### Functional Requirements

| Admin.Genres | Manage video genre taxonomy                                                                                                                              |
| ------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| .Create      | System shall allow administrators to create new video genres with unique names                                                                           |
| .Rename      | System shall allow renaming of existing genres; all associated videos shall be automatically updated                                                     |
| .Delete      | System shall allow deletion of a genre only if it is not currently assigned to any video; otherwise, system shall block deletion or require reassignment |
| .Consistency | System shall ensure genre list is consistent across search filters, video forms, and analytics dashboards                                                |
| .Import      | System shall support bulk import of genres via CSV file                                                                                                  |

---

### **UC-13: View User Statistics**

| Usage Context             | Administrator analyzes aggregated user metrics: subscriber ratio, daily active users, geographic distribution, etc.                                           |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Scope                     | Admin panel, analytics dashboard                                                                                                                              |
| Primary Actor             | Administrator                                                                                                                                                 |
| Precondition              | - Administrator is authenticated with admin privileges<br>- System has collected user data over the requested period                                          |
| Success Guarantees        | - Data is updated **hourly**<br>- Supports filtering by date range, region, subscription status<br>- Visualized via interactive charts, tables, and KPI cards |
| Trigger                   | Administrator opens “Analytics” → “User Statistics”                                                                                                           |
| Main Scenario             | View User Statistics                                                                                                                                          |
| 1                         | System loads the user analytics dashboard with default metrics (total users, DAU, subscriber %)                                                               |
| 2                         | Administrator sets a custom date range and applies additional filters                                                                                         |
| 3                         | System updates visualizations: user growth trend, regional heatmap, subscription conversion funnel                                                            |
| 4                         | Administrator exports the report as PDF or CSV                                                                                                                |
| Extensions                | 3.1. Compare periods                                                                                                                                          |
| 1                         | System shows % change vs. previous period for all key metrics                                                                                                 |
| Exceptions                | 2.1. E-1. No data available                                                                                                                                   |
| 1                         | System displays: “No user data found for the selected period.”                                                                                                |
| Technology & Data Changes | - OLAP data warehouse (**ClickHouse**) for fast aggregation<br>- GDPR-compliant anonymization of personal data in reports                                     |

### Functional Requirements

| Admin.Analytics.Users | View aggregated user statistics                                                                                                  |
| --------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| .DataFreshness        | System shall update user statistics at least once per hour                                                                       |
| .Metrics              | System shall display key metrics: total users, daily active users (DAU), subscriber conversion rate (%), geographic distribution |
| .Filtering            | System shall allow filtering by date range, region, and subscription status                                                      |
| .Visualization        | System shall present data using interactive charts (line, bar, pie) and sortable tables                                          |
| .Comparison           | System shall support period-over-period comparison with % change indicators                                                      |
| .Export               | System shall allow export of reports in PDF and CSV formats                                                                      |
| .Privacy              | All user-level data in reports shall be anonymized in compliance with data protection regulations                                |

---

### **UC-14: View Viewing Statistics**

| Usage Context             | Administrator reviews platform-wide viewing patterns: most-watched genres, peak hours, average watch duration, etc.                          |
| ------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| Scope                     | Admin panel, analytics dashboard                                                                                                             |
| Primary Actor             | Administrator                                                                                                                                |
| Precondition              | - Administrator is authenticated with admin privileges<br>- Viewing data exists for the requested period                                     |
| Success Guarantees        | - Statistics are accurate and refreshed **hourly**<br>- Drill-down by genre, time, or video is supported<br>- Export functionality available |
| Trigger                   | Administrator opens “Analytics” → “Viewing Statistics”                                                                                       |
| Main Scenario             | View Viewing Statistics                                                                                                                      |
| 1                         | System displays high-level metrics: total views, avg. watch time, top genres                                                                 |
| 2                         | Administrator selects filters (e.g., “Last 30 days”, “Documentary genre”)                                                                    |
| 3                         | System updates charts: views over time, genre distribution, top 10 videos                                                                    |
| 4                         | Administrator drills into a specific video to see its detailed performance                                                                   |
| Extensions                | 3.1. Trend analysis                                                                                                                          |
| 1                         | System highlights emerging trends (e.g., “+40% views in Sci-Fi this week”)                                                                   |
| Exceptions                | 2.1. E-1. Insufficient data                                                                                                                  |
| 1                         | System displays: “Not enough viewing data to generate insights.”                                                                             |
| Technology & Data Changes | - Event-based logging of every play/start/stop action to Kafka<br>- Aggregation pipelines for real-time dashboards                           |

### Functional Requirements

| Admin.Analytics.Views | View aggregated viewing statistics                                                                |
| --------------------- | ------------------------------------------------------------------------------------------------- |
| .DataCollection       | System shall log every playback start, stop, and duration event for analytics                     |
| .Aggregation          | System shall aggregate viewing data by video, genre, time of day, and user segment                |
| .KeyInsights          | System shall display: total views, average watch duration, top-performing genres, trending videos |
| .DrillDown            | System shall allow clicking on a metric (e.g., a genre) to view detailed breakdowns               |
| .TrendDetection       | System shall highlight significant changes (e.g., “+40% views in Sci-Fi this week”)               |
| .Export               | System shall allow export of viewing reports in PDF and CSV formats                               |
| .DataRetention        | System shall retain raw viewing logs for at least **90 days** for audit and reprocessing          |
