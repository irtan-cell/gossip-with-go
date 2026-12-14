import { useParams } from "react-router-dom";

function PostPage() {
  const { postId } = useParams();

  return <h1>Post {postId}</h1>;
}

export default PostPage;
