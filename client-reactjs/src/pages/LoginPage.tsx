import { Alert, AlertIcon, Button, FormControl, FormLabel, Input, Link as ChakraLink, Stack, Text } from "@chakra-ui/react";
import { FormEvent, useState } from "react";
import { Link as RouterLink, Navigate, useLocation, useNavigate } from "react-router-dom";
import { useAuth } from "../auth/useAuth";
import AuthLayout from "./AuthLayout";

export default function LoginPage() {
	const { user, login } = useAuth();
	const navigate = useNavigate();
	const location = useLocation();
	const from = (location.state as { from?: string } | null)?.from ?? "/";

	const [email, setEmail] = useState("");
	const [password, setPassword] = useState("");
	const [error, setError] = useState("");
	const [busy, setBusy] = useState(false);

	if (user) return <Navigate to='/' replace />;

	const submit = async (e: FormEvent) => {
		e.preventDefault();
		setError("");
		setBusy(true);
		try {
			await login(email, password);
			navigate(from, { replace: true });
		} catch (err) {
			setError(err instanceof Error ? err.message : "Login failed");
		} finally {
			setBusy(false);
		}
	};

	return (
		<AuthLayout title='Sign in' subtitle='Welcome back! Sign in to see your tasks.'>
			<form onSubmit={submit} noValidate>
				<Stack spacing={4}>
					{error && (
						<Alert status='error' borderRadius='md' data-testid='form-error'>
							<AlertIcon />
							{error}
						</Alert>
					)}
					<FormControl isRequired>
						<FormLabel>E-mail</FormLabel>
						<Input name='email' type='email' autoComplete='email' value={email} onChange={(e) => setEmail(e.target.value)} data-testid='email' />
					</FormControl>
					<FormControl isRequired>
						<FormLabel>Password</FormLabel>
						<Input name='password' type='password' autoComplete='current-password' value={password} onChange={(e) => setPassword(e.target.value)} data-testid='password' />
					</FormControl>
					<Button type='submit' colorScheme='blue' isLoading={busy} data-testid='submit'>
						Sign in
					</Button>
					<Text fontSize='sm'>
						<ChakraLink as={RouterLink} to='/forgot-password' color='blue.300' data-testid='forgot-link'>
							Forgot your password?
						</ChakraLink>
					</Text>
					<Text fontSize='sm'>
						No account yet?{" "}
						<ChakraLink as={RouterLink} to='/register' color='blue.300' data-testid='register-link'>
							Create one
						</ChakraLink>
					</Text>
				</Stack>
			</form>
		</AuthLayout>
	);
}
