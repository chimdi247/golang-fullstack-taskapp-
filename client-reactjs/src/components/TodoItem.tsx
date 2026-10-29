import { Badge, Box, Flex, Spinner, Text } from "@chakra-ui/react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { FaCheckCircle } from "react-icons/fa";
import { MdDelete } from "react-icons/md";
import { api } from "../api";
import { useAuth } from "../auth/useAuth";
import { Todo } from "./TodoList";

const TodoItem = ({ todo }: { todo: Todo }) => {
	const queryClient = useQueryClient();
	const { user } = useAuth();
	const refresh = () => queryClient.invalidateQueries({ queryKey: ["todos", user?.id] });

	const { mutate: updateTodo, isPending: isUpdating } = useMutation({
		mutationKey: ["updateTodo", todo._id],
		mutationFn: () => api(`/todos/${todo._id}`, { method: "PATCH" }),
		onSuccess: refresh,
	});

	const { mutate: deleteTodo, isPending: isDeleting } = useMutation({
		mutationKey: ["deleteTodo", todo._id],
		mutationFn: () => api(`/todos/${todo._id}`, { method: "DELETE" }),
		onSuccess: refresh,
	});

	return (
		<Flex gap={2} alignItems={"center"} data-testid='todo-item'>
			<Flex flex={1} alignItems={"center"} border={"1px"} borderColor={"gray.600"} p={2} borderRadius={"lg"} justifyContent={"space-between"}>
				<Text color={todo.completed ? "green.200" : "yellow.100"} textDecoration={todo.completed ? "line-through" : "none"} data-testid='todo-body'>
					{todo.body}
				</Text>
				{todo.completed ? (
					<Badge ml='1' colorScheme='green'>
						Done
					</Badge>
				) : (
					<Badge ml='1' colorScheme='yellow'>
						In Progress
					</Badge>
				)}
			</Flex>
			<Flex gap={2} alignItems={"center"}>
				<Box
					color={"green.500"}
					cursor={"pointer"}
					role='button'
					aria-label='Complete task'
					data-testid='todo-complete'
					onClick={() => !todo.completed && updateTodo()}
				>
					{!isUpdating && <FaCheckCircle size={20} />}
					{isUpdating && <Spinner size={"sm"} />}
				</Box>
				<Box color={"red.500"} cursor={"pointer"} role='button' aria-label='Delete task' data-testid='todo-delete' onClick={() => deleteTodo()}>
					{!isDeleting && <MdDelete size={25} />}
					{isDeleting && <Spinner size={"sm"} />}
				</Box>
			</Flex>
		</Flex>
	);
};
export default TodoItem;
