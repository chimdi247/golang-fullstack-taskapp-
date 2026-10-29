import { Box, Container, Heading, Text, useColorModeValue } from "@chakra-ui/react";
import { ReactNode } from "react";

export default function AuthLayout({ title, subtitle, children }: { title: string; subtitle?: string; children: ReactNode }) {
	return (
		<Container maxW='md' py={12}>
			<Box bg={useColorModeValue("white", "gray.700")} p={8} borderRadius='lg' boxShadow='lg'>
				<Heading size='lg' mb={2} data-testid='page-title'>
					{title}
				</Heading>
				{subtitle && (
					<Text mb={6} color='gray.500'>
						{subtitle}
					</Text>
				)}
				{children}
			</Box>
		</Container>
	);
}
