import { createBrowserRouter } from "react-router-dom";

import App from "./App";
import HomePage from "./pages/HomePage";
import LoginPage from "./pages/LoginPage";
import NewPostPage from "./pages/NewPostPage";
import NewTopicPage from "./pages/NewTopicPage";
import NotFoundPage from "./pages/NotFoundPage";
import PostPage from "./pages/PostPage";
import RegisterPage from "./pages/RegisterPage";
import TopicPage from "./pages/TopicPage";

export const router = createBrowserRouter([
  {
    element: <App />,
    children: [
      {
        index: true,
        path: "/",
        element: <HomePage />,
      },
      {
        path: "/register",
        element: <RegisterPage />,
      },
      {
        path: "/login",
        element: <LoginPage />,
      },
      {
        path: "/topics/new",
        element: <NewTopicPage />,
      },
      {
        path: "/topics/:topicId",
        element: <TopicPage />,
      },
      {
        path: "/posts/:postId",
        element: <PostPage />,
      },
      {
        path: "/topics/:topicId/posts/new",
        element: <NewPostPage />,
      },
      {
        path: "*",
        element: <NotFoundPage />,
      },
    ],
  },
]);
