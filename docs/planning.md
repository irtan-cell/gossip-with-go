# Gossip with Go — Project Plan

> **Last updated:** 13 December 2026  
> **Mid-submission deadline:** 3 January 2027  
> **Final-submission deadline:** 24 January 2027

## 1. Product Scope and User Journey

### 1.1 Product Purpose

Gossip with Go is a lightweight online discussion forum inspired by Reddit. It allows people to organise discussions into topics, publish posts within those topics, and comment on individual posts. It focuses on providing a simple and understandable discussion experience rather than replicating all of Reddit's features.

### 1.2 Target Users

The application is intended for people who:

- Want to browse discussions organised by subject.
- Want to start discussions about a particular topic.
- Want to participate in discussions by commenting on posts.
- Prefer a straightforward forum without complicated social features.

### 1.3 Main User Journey

A typical user journey is:

1. A visitor opens the application.
2. The visitor browses the available topics.
3. The visitor opens a topic and reads its posts.
4. The visitor opens a post and reads its comments.
5. The visitor registers or logs in to create a topic, post, or comment.
6. The authenticated user edits or deletes content they own.
7. The user logs out when finished.

### 1.4 MVP scope

The minimum viable product must support:

- User registration using a username and password.
- User login and logout.
- Publicly browsing topics, posts and comments.
- Creating, reading, updating and deleting topics.
- Creating, reading, updating and deleting posts.
- Creating, reading, updating and deleting comments.
- Backend enforcement of ownership rules.
- Persistent storage in MySQL.
- Communication between the React frontend and Go backend through REST APIs.
- Clear loading, empty, success, validation and error states for users.

### 1.5 Features outside the initial MVP

The following will not be implemented until the required forum is complete and stable:

- Voting or reaction systems.
- Search.
- Email verification.
- Password reset.
- Image or video uploads.
- Replies to comments.
- Sort posts by recent comments.

A one-level comment-reply feature may be implemented after flat comments work correctly.

## 2. Requirements

### 2.1 User stories

#### Must-have stories
| ID | User story |
|---|---|
| US01 | As a visitor, I want to browse the topic list so that I can discover available discussions. |
| US02 | As a visitor, I want to open a topic so that I can view the posts belonging to it. |
| US03 | As a visitor, I want to open a post so that I can read its content and comments. |
| US04 | As a visitor, I want to register with a username and password so that I can participate in discussions. |
| US05 | As a registered user, I want to log in so that I can access my account. |
| US06 | As an authenticated user, I want to log out so that I can end my session securely. |
| US07 | As an authenticated user, I want to create a topic so that I can establish a new area of discussion. |
| US08 | As a topic creator, I want to edit my topic’s description so that I can keep its purpose clear. |
| US09 | As a topic creator, I want to delete my own topic when it has no posts, so that I can remove an unused discussion area. |
| US10 | As an authenticated user, I want to create a post inside a topic so that I can begin a discussion. |
| US11 | As a post author, I want to edit my post’s body so that I can correct or improve it. |
| US12 | As a post author, I want to delete my post so that its content is no longer shown while its existing comments remain available. |
| US13 | As an authenticated user, I want to comment on a post so that I can participate in its discussion. |
| US14 | As a comment author, I want to edit my comment so that I can correct or clarify it. |
| US15 | As a comment author, I want to delete my comment so that I can remove it. |
| US16 | As a user, I want clear loading, success, validation and error feedback so that I understand what the application is doing. |
| US17 | As a user, I want clear empty states so that I understand when a topic has no posts or a post has no comments. |

#### Should-have stories
| ID | User story |
|---|---|
| US18 | As a user, I want confirmation before destructive actions so that I do not delete content accidentally. |
| US19 | As a user, I want the application to work on different screen sizes so that I can use it on a phone or computer. |

### 2.2 Key use cases

#### UC01: Register an account

**Actor:** Visitor

**Preconditions:**

- The visitor is not logged in.

**Main flow:**

1. The visitor opens the registration page.
2. The visitor enters a username and password.
3. The application validates the details and creates the account.
4. The application confirms that registration succeeded.

**Extensions:**

- 2a. The visitor submits blank or invalid details.
  - 2a1. The application explains which details must be corrected.
  - 2a2. The visitor enters corrected details.
  - Steps 2a1–2a2 repeat until the details are valid.
  - The use case resumes from step 3.

- 3a. The username is already registered.
  - 3a1. The application informs the visitor.
  - 3a2. The visitor enters a different username.
  - The use case resumes from step 3.

#### UC02: Log in

**Actor:** Registered user

**Preconditions:**

- The user is not logged in.

**Main flow:**

1. The user opens the login page.
2. The user enters their username and password.
3. The application validates the details and authenticates the user.
4. The application confirms that login succeeded.

**Extensions:**

- 2a. The user submits blank details.
  - 2a1. The application explains which details must be entered.
  - 2a2. The user enters the missing details.
  - The use case resumes from step 3.

- 3a. The username or password is incorrect.
  - 3a1. The application informs the user that the login details are invalid.
  - 3a2. The user enters different details.
  - The use case resumes from step 3.

#### UC03: Create a topic

**Actor:** Authenticated user

**Preconditions:**

- The user is logged in.

**Main flow:**

1. The user requests to create a topic.
2. The user enters a topic name and description.
3. The application validates the details and creates the topic.
4. The application displays the newly created topic.

**Extensions:**

- 2a. The user submits blank or invalid topic details.
  - 2a1. The application explains which details must be corrected.
  - 2a2. The user enters corrected details.
  - The use case resumes from step 3.

#### UC04: Create a post

**Actor:** Authenticated user

**Preconditions:**

- The user is logged in.
- The selected topic exists.

**Main flow:**

1. The user opens a topic.
2. The user requests to create a post.
3. The user enters a title and body.
4. The application validates the details and creates the post.
5. The application displays the newly created post.

**Extensions:**

- 3a. The user submits blank or invalid post details.
  - 3a1. The application explains which details must be corrected.
  - 3a2. The user enters corrected details.
  - The use case resumes from step 4.

- 4a. The user’s session has expired.
  - 4a1. The application requests that the user log in again.
  - The use case ends.

#### UC05: Add a comment

**Actor:** Authenticated user

**Preconditions:**

- The user is logged in.
- The selected post exists.

**Main flow:**

1. The user opens a post.
2. The user requests to add a comment.
3. The user enters a comment.
4. The application validates the comment and creates it.
5. The application displays the new comment.

**Extensions:**

- 3a. The user submits a blank or invalid comment.
  - 3a1. The application explains what must be corrected.
  - 3a2. The user enters a corrected comment.
  - The use case resumes from step 4.

- 4a. The user’s session has expired.
  - 4a1. The application requests that the user log in again.
  - The use case ends.

Unexpected application or server failures should display a general error message without creating partial or invalid data.

### 2.3 Registration rules

#### Username

- Surrounding whitespace will be removed.
- Usernames must contain between 3 and 30 characters.
- Usernames may contain only letters, numbers and underscores.
- Usernames will be stored in lowercase so that uniqueness is case-insensitive.

#### Password

- Passwords must contain at least 8 characters.
- Passwords will not be trimmed.
- Only the password hash will be stored.

The backend will enforce these rules.

### 2.4 Ownership rules

#### General rules

- Anyone may read topics, posts and comments.
- A user must be authenticated to create content.
- Authentication and ownership must be checked by the backend.

#### Topic rules

- Any authenticated user may create a topic.
- A topic name must be unique and cannot be changed after creation.
- Only the topic creator may edit its description.
- Only the topic creator may delete it.
- A topic may only be deleted when it has no posts.

#### Post rules

- Any authenticated user may create a post inside an existing topic.
- A post title cannot be changed after publication.
- Only the post author may edit its body.
- Only the post author may delete it.
- Deleting a post removes it from normal post listings and hides its content.
- Existing comments remain accessible through the post’s direct URL.
- Deleted posts cannot receive new comments.
- The user must receive a confirmation warning before deletion.

#### Comment rules

- Any authenticated user may comment on an existing post.
- Only the comment author may edit or delete it.
- A comment must belong to exactly one post.

## 3. UI and Navigation Plan

### 3.1 Main pages and routes

| Page | Route | Access | Purpose |
|---|---|---|---|
| Topic list | `/` | Public | Browse topics |
| Registration | `/register` | Public | Create an account |
| Login | `/login` | Public | Log in |
| Create topic | `/topics/new` | Authenticated | Create a topic |
| Topic detail | `/topics/:topicId` | Public | View topic details and posts |
| Edit topic | `/topics/:topicId/edit` | Topic creator | Edit a topic |
| Create post | `/topics/:topicId/posts/new` | Authenticated | Create a post |
| Post detail | `/posts/:postId` | Public | View a post and its comments |
| Edit post | `/posts/:postId/edit` | Post author | Edit a post |
| Not found | `*` | Public | Handle unknown routes |

Comments will be created and edited directly on the post page rather than through separate pages.

### 3.2 Shared UI elements

Likely shared elements include:

- An application header.
- Loading, empty and error feedback.
- Reusable forms where appropriate.
- Confirmation dialogs for destructive actions.
- A reusable protected-route component for pages and actions that require authentication.

The exact shared components will be decided during implementation.

### 3.3 Required interface states

Where relevant, pages and forms will provide:

- Loading, successful-content, and empty-content states.
- Not-found and general error states for unavailable resources or failed requests.
- Clear form validation errors and success feedback after creating, updating, or deleting content.
- A login prompt when a visitor tries to create, edit, or delete content.
- A permission error when an authenticated user tries to edit or delete content they do not own.

### 3.4 Wireframes

Wireframes will be created for:

1. Topic list.
2. Topic detail and post list.
3. Post detail, comments, and inline comment form.
4. Login and registration.
5. Topic create/edit form.
6. Post create/edit form.

## 4. Relational Data Model

### 4.1 Planned tables

#### `users`

| Column | Type | Constraints |
|---|---|---|
| `id` | `BIGINT UNSIGNED` | Primary key, auto increment |
| `username` | `VARCHAR(30)` | Not null, unique |
| `password_hash` | `VARCHAR(255)` | Not null |
| `created_at` | `DATETIME(6)` | Not null |
| `updated_at` | `DATETIME(6)` | Not null |

#### `topics`

| Column | Type | Constraints |
|---|---|---|
| `id` | `BIGINT UNSIGNED` | Primary key, auto increment |
| `creator_id` | `BIGINT UNSIGNED` | Foreign key to `users.id`, not null |
| `name` | `VARCHAR(80)` | Not null, unique |
| `description` | `VARCHAR(500)` | Not null |
| `created_at` | `DATETIME(6)` | Not null |
| `updated_at` | `DATETIME(6)` | Not null |

Topic names are permanent after creation. Only the description may be updated.

#### `posts`

| Column | Type | Constraints |
|---|---|---|
| `id` | `BIGINT UNSIGNED` | Primary key, auto increment |
| `topic_id` | `BIGINT UNSIGNED` | Foreign key to `topics.id`, not null |
| `author_id` | `BIGINT UNSIGNED` | Foreign key to `users.id`, not null |
| `title` | `VARCHAR(200)` | Not null |
| `body` | `TEXT` | Not null |
| `deleted_at` | `DATETIME(6)` | Nullable |
| `created_at` | `DATETIME(6)` | Not null |
| `updated_at` | `DATETIME(6)` | Not null |

Post titles are permanent after publication. Only the body may be updated.

A `NULL` value for `deleted_at` means that the post is active. A non-null value means that the post is deleted and shown as a deleted placeholder at its original link, while its comments remain visible.

#### `comments`

| Column | Type | Constraints |
|---|---|---|
| `id` | `BIGINT UNSIGNED` | Primary key, auto increment |
| `post_id` | `BIGINT UNSIGNED` | Foreign key to `posts.id`, not null |
| `author_id` | `BIGINT UNSIGNED` | Foreign key to `users.id`, not null |
| `body` | `TEXT` | Not null |
| `created_at` | `DATETIME(6)` | Not null |
| `updated_at` | `DATETIME(6)` | Not null |

If replies to comments are added in a future version, the `comments` table will be extended with `parent_comment_id` and `deleted_at` columns. This will allow deleted parent comments to remain as placeholders while preserving their replies.

The `post_id` remains present on replies so that all comments belonging to a post can be loaded efficiently in one query.

### 4.2 Relationships

- One user may create many topics.
- One user may author many posts.
- One user may author many comments.
- One topic may contain many posts.
- One post may contain many comments.
- Each topic, post and comment has exactly one creator or author.

### 4.3 Deletion behaviour

#### Topic deletion

A topic is considered empty only when no rows in `posts` refer to it.

When the topic creator deletes an empty topic:

1. The backend checks that the authenticated user is the creator.
2. The backend checks that no post rows refer to the topic.
3. The topic is permanently deleted.
4. Its previous URL returns `404 Not Found`.

A topic whose visible posts have all been deleted may appear empty to visitors, but it still contains preserved discussion history. The interface should explain why it cannot be deleted.

#### Post deletion

Post deletion depends on whether the post has comments.

If the post has no comments:

1. The post is permanently deleted.
2. It disappears from the topic's post list.
3. Its direct URL returns `404 Not Found`.

If the post has comments:

1. The post row is retained as a deleted placeholder record.
2. `deleted_at` is set to the deletion time.
3. The title and body are replaced with a deletion placeholder.
4. The post is excluded from normal topic listings.
5. Its direct URL remains accessible.
6. Existing comments remain visible.
7. New comments are rejected.
8. The deleted post cannot be edited.

#### Comment deletion

Comments have no replies in the initial MVP. When a comment author deletes their own comment, the application permanently removes the comment and its content is no longer displayed.

If replies are added in a later version, comment deletion will be reconsidered so that deleting a parent comment does not remove other users’ replies.

### 4.4 Foreign-key behaviour

| Relationship | Deletion behaviour |
|---|---|
| `topics.creator_id → users.id` | Restrict |
| `posts.topic_id → topics.id` | Restrict |
| `posts.author_id → users.id` | Restrict |
| `comments.post_id → posts.id` | Restrict |
| `comments.author_id → users.id` | Restrict |

Restrictive foreign keys act as a final database safeguard:

- A topic with posts cannot be accidentally deleted.
- A post with comments cannot be accidentally hard-deleted.

### 4.5 Indexes

Planned indexes include:

- Unique index on `users.username`.
- Unique index on `topics.name`.
- Composite index on `posts(topic_id, deleted_at, created_at, id)`.
- Composite index on `comments(post_id, created_at, id)`.

### 4.6 Default content ordering

- Topics are displayed alphabetically by name.
- Posts within a topic are displayed newest first.
- Comments within a post are displayed oldest first.

### 4.7 Common queries and efficiency

#### Topic list

One query joins `topics` with `users` to retrieve each topic and its creator.

#### Topic page

The page requires:

1. One query for the topic and its creator.
2. One query for active posts and their authors.

Deleted posts are excluded using:

```sql
WHERE topic_id = ?
  AND deleted_at IS NULL
```

#### Post page

The page requires:

1. One query for the post, topic and author.
2. One query for its comments and comment authors.

If the post is deleted, the API returns a deleted placeholder instead of its original title, body and author.

#### Comments

All comments for a post can be loaded using one query:

```sql
SELECT ...
FROM comments
WHERE post_id = ?
ORDER BY created_at ASC, id ASC;
```

### 4.8 Schema diagram

An entity-relationship diagram will show the four tables (`users`, `topics`, `posts`, and `comments`), their primary and foreign keys, and the one-to-many relationships between them.

## 5. Technical Design

### 5.1 Frontend technologies

The frontend will use:

- React.
- TypeScript.
- Vite.
- React Router.
- Material UI.
- React Context for authentication state.
- The Fetch API for HTTP requests.
- Prettier for code formatting.
- ESLint for code-quality checks.

### 5.2 Frontend code structure

**Status: To be confirmed during implementation.**

The frontend will be organised by feature where practical. Shared application setup, API code, UI components, and TypeScript types will be extracted only when reuse becomes clear.

### 5.3 Backend technologies

The backend will use:

- Go.
- Gin for the API.
- MySQL for storing data.
- bcrypt for password hashing.
- JWTs for authentication.

### 5.4 Backend code structure

**Status: To be confirmed during implementation.**

The existing backend separates application startup from API routing and handlers. Additional packages will be introduced when their responsibilities become clear.

### 5.5 API design

**Status: To be confirmed feature by feature.**

The API will use REST routes under `/api/v1`. Routes will be added for authentication, topics, posts and comments as their respective features are implemented.

## 6. Implementation Plan

My current plan is:

1. Set up the frontend with routing, MUI, the main layout, and basic pages.
2. Connect the backend to MySQL and set up database migrations.
3. Add registration, login, logout, and authentication.
4. Add topic features, including the ownership and deletion rules.
5. Add posts, including body editing and the planned deletion behaviour.
6. Add comments to the post page.
7. Add one-level comment replies if there is enough time.
8. Check the validation and UI states, test the main user flows, and finish the documentation.

I will add validation, error handling, and ownership checks as I build each feature rather than leaving them until the end.

I may change this order if I find a more practical approach during implementation.

## 7. Validation and Testing

**Status: To be planned alongside each feature.**

The backend will be tested particularly for input validation, authentication and ownership rules. The completed application will also be manually tested through its main user flows.

More specific tests will be recorded as each feature is implemented.

## 8. Open Questions and Decision Log

### Open questions

**To be updated during implementation.**

### Decision log

| Date | Decision | Reason | Consequences |
|---|---|---|---|
| 18 Dec 2026 | Store usernames in lowercase. | This keeps usernames unique regardless of letter case. | Registration and login will normalise usernames before database access. |
| 18 Dec 2026 | Do not automatically log users in after registration. | This keeps registration simpler for the initial version. | Successful registration will direct users to the login page. |
| 24 Dec 2026 | Run CI on Ubuntu using GitHub Actions. | The app is a web application and will likely be hosted on Linux. | Pull requests will run the backend and frontend checks automatically. |
| 24 Dec 2026 | Use JWTs in an HttpOnly cookie for login. | This lets the backend check a user’s login without keeping a separate session record in the database. The cookie also cannot be read by frontend code. | Login requests need to include cookies, and the backend needs to allow credentialed CORS requests. |