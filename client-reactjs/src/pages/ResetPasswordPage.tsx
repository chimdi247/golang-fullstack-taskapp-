import { Alert, AlertIcon, Button, FormControl, FormHelperText, FormLabel, Input, Link as ChakraLink, Stack, Text } from "@chakra-ui/react";
import { FormEvent, useState } from "react";
import { Link as RouterLink, useNavigate, useSearchParams } from "react-router-dom";
import { api } from "../api";
import AuthLayout from "./AuthLayout";

export default function ResetPasswordPage() {
	const [params] = useSearchParams();
	const navigate = useNavigate();
	const token = params.get("token") ?? "";

	const [password, setPassword] = useState("");
	const [confirm, setConfirm] = useState("");
	const [error, setError] = useState("");
	const [done, setDone] = useState(false);
	const [busy, setBusy] = useState(false);

	const submit = async (e: FormEvent) => {
		e.preventDefault();
		setError("");
		if (password !== confirm) {
			setError("The passwords do not match");
			return;
		}
		setBusy(true);
		try {
			await api("/auth/reset-password", { method: "POST", body: { token, password }, auth: false });
			setDone(true);
			setTimeout(() => navigate("/login", { replace: true }), 2500);
		} catch (err) {
			setError(err instanceof Error ? err.message : "Something went wrong");
		} finally {
			setBusy(false);
		}
	};

	if (!token) {
		return (
			<AuthLayout title='Reset your password'>
				<Alert status='error' borderRadius='md' data-testid='form-error'>
					<AlertIcon />
					This reset link is incomplete. Please request a new one.
				</Alert>
				<Text mt={4} fontSize='sm'>
					<ChakraLink as={RouterLink} to='/forgot-password' color='blue.300'>
						Request a new link
					</ChakraLink>
				</Text>
			</AuthLayout>
		);
	}

	return (
		<AuthLayout title='Choose a new password'>
			<form onSubmit={submit} noValidate>
				<Stack spacing={4}>
					{error && (
						<Alert status='error' borderRadius='md' data-testid='form-error'>
							<AlertIcon />
							{error}
						</Alert>
					)}
					{done && (
						<Alert status='success' borderRadius='md' data-testid='form-success'>
							<AlertIcon />
							Your password has been updated. Redirecting to sign in...
						</Alert>
					)}
					<FormControl isRequired>
						<FormLabel>New password</FormLabel>
						<Input name='password' type='password' autoComplete='new-password' value={password} onChange={(e) => setPassword(e.target.value)} data-testid='password' />
						<FormHelperText>At least 8 characters, with a letter and a number.</FormHelperText>
					</FormControl>
					<FormControl isRequired>
						<FormLabel>Confirm new password</FormLabel>
						<Input name='confirm' type='password' autoComplete='new-password' value={confirm} onChange={(e) => setConfirm(e.target.value)} data-testid='confirm' />
					</FormControl>
					<Button type='submit' colorScheme='blue' isLoading={busy} isDisabled={done} data-testid='submit'>
						Update password
					</Button>
					<Text fontSize='sm'>
						<ChakraLink as={RouterLink} to='/login' color='blue.300'>
							Back to sign in
						</ChakraLink>
					</Text>
				</Stack>
			</form>
		</AuthLayout>
	);
}
