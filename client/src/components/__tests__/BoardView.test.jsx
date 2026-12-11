import React from 'react';
import { render, screen, within, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Routes, Route } from 'react-router-dom';
import BoardView from '../BoardView';
import { projectService } from '../../services/projectService';

jest.mock('../../services/projectService', () => ({
    projectService: {
        getBoard: jest.fn(),
        updateTaskStatus: jest.fn(),
    },
}));

const todoStatus = { id: 's-todo', name: 'To Do', color: '#111111', status_type: 'todo' };
const doneStatus = { id: 's-done', name: 'Done', color: '#222222', status_type: 'completed' };

const makeTask = (id, title, status, extra = {}) => ({
    id,
    title,
    description: '',
    priority: 'high',
    status_id: status.id,
    status,
    assignee: null,
    creator: null,
    due_date: null,
    start_date: null,
    created_at: null,
    updated_at: null,
    tags: [],
    parent_task_id: null,
    metrics: { subtasks_count: 0, comments_count: 0 },
    ...extra,
});

const boardResponse = {
    columns: [
        { id: 'c-1', status: todoStatus },
        { id: 'c-2', status: doneStatus },
    ],
    lanes: [
        {
            id: 'lane-1',
            title: 'High Priority',
            color: '#ff0000',
            position: 1,
            rule_condition: {},
            tasks: [
                makeTask('t-1', 'Task in todo', todoStatus),
                makeTask('t-2', 'Task in done', doneStatus),
            ],
        },
        {
            id: 'lane-2',
            title: 'Empty Lane',
            color: '#00ff00',
            position: 2,
            rule_condition: {},
            tasks: [],
        },
    ],
};

const renderBoard = () =>
    render(
        <MemoryRouter initialEntries={['/projects/project-1']}>
            <Routes>
                <Route path="/projects/:projectId" element={<BoardView />} />
            </Routes>
        </MemoryRouter>
    );

describe('BoardView', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    test('shows loading state before the board is fetched', async () => {
        let resolveBoard;
        projectService.getBoard.mockReturnValue(
            new Promise((resolve) => {
                resolveBoard = resolve;
            })
        );

        const { container } = renderBoard();

        expect(container.querySelector('.app-loading-container')).toBeInTheDocument();
        expect(projectService.getBoard).toHaveBeenCalledWith('project-1');

        // resolve to avoid leaving a pending state after the test
        resolveBoard(boardResponse);
        await screen.findByText('High Priority');
    });

    test('places each card into the column matching its status', async () => {
        projectService.getBoard.mockResolvedValue(boardResponse);

        renderBoard();
        await screen.findByText('High Priority');

        const todoCard = screen.getByText('Task in todo').closest('.board-column');
        const doneCard = screen.getByText('Task in done').closest('.board-column');

        expect(within(todoCard).getByText('To Do')).toBeInTheDocument();
        expect(within(todoCard).getByText('Task in todo')).toBeInTheDocument();
        expect(within(todoCard).queryByText('Task in done')).not.toBeInTheDocument();

        expect(within(doneCard).getByText('Done')).toBeInTheDocument();
        expect(within(doneCard).getByText('Task in done')).toBeInTheDocument();
        expect(within(doneCard).queryByText('Task in todo')).not.toBeInTheDocument();
    });

    test('renders empty lanes with zero task count and empty-state placeholders', async () => {
        projectService.getBoard.mockResolvedValue(boardResponse);

        renderBoard();
        await screen.findByText('Empty Lane');

        const emptyLane = screen.getByText('Empty Lane').closest('.priority-lane');
        expect(within(emptyLane).getAllByText('No tasks')).toHaveLength(2);
        expect(emptyLane.querySelector('.lane-header .task-count')).toHaveTextContent('0');

        const filledLane = screen.getByText('High Priority').closest('.priority-lane');
        expect(filledLane.querySelector('.lane-header .task-count')).toHaveTextContent('2');
    });

    test('shows an error message when board loading fails', async () => {
        const consoleSpy = jest.spyOn(console, 'error').mockImplementation(() => {});
        projectService.getBoard.mockRejectedValue(new Error('Board service unavailable'));

        renderBoard();

        expect(await screen.findByText('Board service unavailable')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: /retry/i })).toBeInTheDocument();

        consoleSpy.mockRestore();
    });

    test('retries loading the board after an error', async () => {
        const consoleSpy = jest.spyOn(console, 'error').mockImplementation(() => {});
        projectService.getBoard
            .mockRejectedValueOnce(new Error('Temporary failure'))
            .mockResolvedValueOnce(boardResponse);

        renderBoard();

        expect(await screen.findByText('Temporary failure')).toBeInTheDocument();
        await userEvent.click(screen.getByRole('button', { name: /retry/i }));

        expect(await screen.findByText('High Priority')).toBeInTheDocument();
        await waitFor(() => expect(projectService.getBoard).toHaveBeenCalledTimes(2));

        consoleSpy.mockRestore();
    });
});
