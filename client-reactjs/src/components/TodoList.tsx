import { Flex, Spinner, Stack, Text } from "@chakra-ui/react";
import { useQuery } from "@tanstack/react-query";
import { api } from "../api";
import { useAuth } from "../auth/useAuth";
import TodoItem from "./TodoItem";

export type Todo = {
	_id: string;
	body: string;
	completed: boolean;
};

const TodoList = () => {
	const { user } = useAuth();

	// the user id is part of the cache key: tasks of one account are never shown to another
	const {
		data: todos,
		isLoading,
		error,
	} = useQuery<Todo[]>({
		queryKey: ["todos", user?.id],
		queryFn: () => api<Todo[]>("/todos"),
		enabled: !!user,
	});

	return (
		<>
			<Text
				fontSize={"4xl"}
				textTransform={"uppercase"}
				fontWeight={"bold"}
				textAlign={"center"}
				my={2}
				bgGradient='linear(to-l, #0b85f8, #00ffff)'
				bgClip='text'
			>
				Today's Tasks
			</Text>
			{isLoading && (
				<Flex justifyContent={"center"} my={4}>
					<Spinner size={"xl"} />
				</Flex>
			)}
			{error && (
				<Text color='red.300' textAlign='center' data-testid='todos-error'>
					{error.message}
				</Text>
			)}
			{!isLoading && !error && todos?.length === 0 && (
				<Stack alignItems={"center"} gap='3' data-testid='todos-empty'>
					<Text fontSize={"xl"} textAlign={"center"} color={"gray.500"}>
						All tasks completed! 🤞
					</Text>
					<img src='/go.png' alt='Go logo' width={70} height={70} />
				</Stack>
			)}
			<Stack gap={3} data-testid='todo-list'>
				{todos?.map((todo) => (
					<TodoItem key={todo._id} todo={todo} />
				))}
			</Stack>
		</>
	);
};
export default TodoList;
