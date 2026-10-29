import { Alert, AlertIcon, Button, FormControl, FormLabel, Input, Link as ChakraLink, Stack, Text } from "@chakra-ui/react";
import { FormEvent, useState } from "react";
import { Link as RouterLink } from "react-router-dom";
import { api } from "../api";
import AuthLayout from "./AuthLayout";

export default function ForgotPasswordPage() {
	const [email, setEmail] = useState("");
	const [message, setMessage] = useState("");
	const [error, setError] = useState("");
	const [busy, setBusy] = useState(false);

	const submit = async (e: FormEvent) => {
		e.preventDefault();
		setError("");
		setMessage("");
		setBusy(true);
		try {
			const res = await api<{ message: string }>("/auth/forgot-password", { method: "POST", body: { email }, auth: false });
			setMessage(res.message);
		} catch (err) {
			setError(err instanceof Error ? err.message : "Something went wrong");
		} finally {
			setBusy(false);
		}
	};

	return (
		<AuthLayout title='Forgot your password?' subtitle="Enter your e-mail address and we'll send you a link to choose a new one.">
			<form onSubmit={submit} noValidate>
				<Stack spacing={4}>
					{error && (
						<Alert status='error' borderRadius='md' data-testid='form-error'>
							<AlertIcon />
							{error}
						</Alert>
					)}
					{message && (
						<Alert status='success' borderRadius='md' data-testid='form-success'>
							<AlertIcon />
							{message}
						</Alert>
					)}
					<FormControl isRequired>
						<FormLabel>E-mail</FormLabel>
						<Input name='email' type='email' autoComplete='email' value={email} onChange={(e) => setEmail(e.target.value)} data-testid='email' />
					</FormControl>
					<Button type='submit' colorScheme='blue' isLoading={busy} data-testid='submit'>
						Send reset link
					</Button>
					<Text fontSize='sm'>
						<ChakraLink as={RouterLink} to='/login' color='blue.300' data-testid='login-link'>
							Back to sign in
						</ChakraLink>
					</Text>
				</Stack>
			</form>
		</AuthLayout>
	);
}
