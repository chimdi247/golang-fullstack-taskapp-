import { Alert, AlertIcon, Button, FormControl, FormHelperText, FormLabel, Input, Link as ChakraLink, Stack, Text } from "@chakra-ui/react";
import { FormEvent, useState } from "react";
import { Link as RouterLink, Navigate, useNavigate } from "react-router-dom";
import { useAuth } from "../auth/useAuth";
import AuthLayout from "./AuthLayout";

export default function RegisterPage() {
	const { user, register } = useAuth();
	const navigate = useNavigate();

	const [name, setName] = useState("");
	const [email, setEmail] = useState("");
	const [password, setPassword] = useState("");
	const [confirm, setConfirm] = useState("");
	const [error, setError] = useState("");
	const [busy, setBusy] = useState(false);

	if (user) return <Navigate to='/' replace />;

	const submit = async (e: FormEvent) => {
		e.preventDefault();
		setError("");
		if (password !== confirm) {
			setError("The passwords do not match");
			return;
		}
		setBusy(true);
		try {
			await register(name, email, password);
			navigate("/", { replace: true });
		} catch (err) {
			setError(err instanceof Error ? err.message : "Registration failed");
		} finally {
			setBusy(false);
		}
	};

	return (
		<AuthLayout title='Create your account' subtitle='Your tasks are private - only you can see them.'>
			<form onSubmit={submit} noValidate>
				<Stack spacing={4}>
					{error && (
						<Alert status='error' borderRadius='md' data-testid='form-error'>
							<AlertIcon />
							{error}
						</Alert>
					)}
					<FormControl isRequired>
						<FormLabel>Name</FormLabel>
						<Input name='name' autoComplete='name' value={name} onChange={(e) => setName(e.target.value)} data-testid='name' />
					</FormControl>
					<FormControl isRequired>
						<FormLabel>E-mail</FormLabel>
						<Input name='email' type='email' autoComplete='email' value={email} onChange={(e) => setEmail(e.target.value)} data-testid='email' />
					</FormControl>
					<FormControl isRequired>
						<FormLabel>Password</FormLabel>
						<Input name='password' type='password' autoComplete='new-password' value={password} onChange={(e) => setPassword(e.target.value)} data-testid='password' />
						<FormHelperText>At least 8 characters, with a letter and a number.</FormHelperText>
					</FormControl>
					<FormControl isRequired>
						<FormLabel>Confirm password</FormLabel>
						<Input name='confirm' type='password' autoComplete='new-password' value={confirm} onChange={(e) => setConfirm(e.target.value)} data-testid='confirm' />
					</FormControl>
					<Button type='submit' colorScheme='blue' isLoading={busy} data-testid='submit'>
						Create account
					</Button>
					<Text fontSize='sm'>
						Already registered?{" "}
						<ChakraLink as={RouterLink} to='/login' color='blue.300' data-testid='login-link'>
							Sign in
						</ChakraLink>
					</Text>
				</Stack>
			</form>
		</AuthLayout>
	);
}
