import Container from "@mui/material/Container";
import { Outlet } from "react-router-dom";

import Header from "./components/Header";

function App() {
  return (
    <>
      <Header />
      <Container component="main" maxWidth="md" sx={{ py: 3 }}>
        <Outlet />
      </Container>
    </>
  );
}

export default App;
