import { Flex, Spinner } from "@chakra-ui/react";
import { Navigate, Outlet, useLocation } from "react-router-dom";
import { useAuth } from "./useAuth";

/** Renders the nested routes only for signed-in users; everybody else is sent to /login. */
export default function ProtectedRoute() {
	const { user, loading } = useAuth();
	const location = useLocation();

	if (loading) {
		return (
			<Flex justifyContent='center' mt={20}>
				<Spinner size='xl' />
			</Flex>
		);
	}
	if (!user) return <Navigate to='/login' replace state={{ from: location.pathname }} />;
	return <Outlet />;
}
