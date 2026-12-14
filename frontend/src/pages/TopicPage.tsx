import { useParams } from "react-router-dom";

function TopicPage() {
  const { topicId } = useParams();

  return (
    <>
      <h1>Topic {topicId}</h1>
      <h2>List of posts</h2>
    </>
  );
}

export default TopicPage;
