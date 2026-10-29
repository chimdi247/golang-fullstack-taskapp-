import { Container, Stack } from "@chakra-ui/react";
import { Navigate, Route, Routes } from "react-router-dom";
import ProtectedRoute from "./auth/ProtectedRoute";
import Navbar from "./components/Navbar";
import TodoForm from "./components/TodoForm";
import TodoList from "./components/TodoList";
import ForgotPasswordPage from "./pages/ForgotPasswordPage";
import LoginPage from "./pages/LoginPage";
import RegisterPage from "./pages/RegisterPage";
import ResetPasswordPage from "./pages/ResetPasswordPage";

function Tasks() {
	return (
		<Container>
			<TodoForm />
			<TodoList />
		</Container>
	);
}

function App() {
	return (
		<Stack minH='100vh'>
			<Navbar />
			<Routes>
				<Route path='/login' element={<LoginPage />} />
				<Route path='/register' element={<RegisterPage />} />
				<Route path='/forgot-password' element={<ForgotPasswordPage />} />
				<Route path='/reset-password' element={<ResetPasswordPage />} />
				<Route element={<ProtectedRoute />}>
					<Route path='/' element={<Tasks />} />
				</Route>
				<Route path='*' element={<Navigate to='/' replace />} />
			</Routes>
		</Stack>
	);
}

export default App;
