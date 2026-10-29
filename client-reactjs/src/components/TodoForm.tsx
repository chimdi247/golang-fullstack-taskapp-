import { Button, Flex, Input, Spinner, Text } from "@chakra-ui/react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { FormEvent, useState } from "react";
import { IoMdAdd } from "react-icons/io";
import { api } from "../api";
import { useAuth } from "../auth/useAuth";

const TodoForm = () => {
	const [newTodo, setNewTodo] = useState("");
	const { user } = useAuth();
	const queryClient = useQueryClient();

	const {
		mutate: createTodo,
		isPending: isCreating,
		error,
	} = useMutation({
		mutationKey: ["createTodo"],
		mutationFn: (body: string) => api("/todos", { method: "POST", body: { body } }),
		onSuccess: () => {
			setNewTodo("");
			queryClient.invalidateQueries({ queryKey: ["todos", user?.id] });
		},
	});

	const submit = (e: FormEvent) => {
		e.preventDefault();
		if (newTodo.trim() === "") return;
		createTodo(newTodo);
	};

	return (
		<form onSubmit={submit}>
			<Flex gap={2}>
				<Input
					type='text'
					name='todo'
					placeholder='What needs to be done?'
					value={newTodo}
					onChange={(e) => setNewTodo(e.target.value)}
					data-testid='todo-input'
				/>
				<Button mx={2} type='submit' _active={{ transform: "scale(.97)" }} data-testid='todo-add' aria-label='Add task'>
					{isCreating ? <Spinner size={"xs"} /> : <IoMdAdd size={30} />}
				</Button>
			</Flex>
			{error && (
				<Text color='red.300' mt={2} data-testid='todo-error'>
					{error.message}
				</Text>
			)}
		</form>
	);
};
export default TodoForm;
