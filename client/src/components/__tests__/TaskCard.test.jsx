import React from 'react';
import { render, screen, within } from '@testing-library/react';
import { MemoryRouter, Routes, Route } from 'react-router-dom';
import TaskCard from '../TaskCard';

const baseTask = {
    id: 'task-1',
    project_id: 'project-1',
    title: 'Fix the login bug',
    priority: 'critical',
    assignee: { first_name: 'Sarah', last_name: 'Smith', color: '#3B82F6' },
    due_date: '2020-01-15T00:00:00Z',
    parent_task_id: null,
    tags: [
        { id: 'tag-1', title: 'urgent', color: '#EF4444' },
        { id: 'tag-2', title: 'bug', color: '#DC2626' },
        { id: 'tag-3', title: 'backend', color: '#10B981' },
    ],
    metrics: { subtasks_count: 4, comments_count: 7 },
};

const renderCard = (task = baseTask) =>
    render(
        <MemoryRouter initialEntries={['/projects/project-1']}>
            <Routes>
                <Route path="/projects/:projectId" element={<TaskCard task={task} />} />
            </Routes>
        </MemoryRouter>
    );

describe('TaskCard', () => {
    test('renders the task title as a link to the task page', () => {
        renderCard();

        const link = screen.getByRole('link', { name: 'Fix the login bug' });
        expect(link).toBeInTheDocument();
        expect(link).toHaveAttribute('href', '/projects/project-1/task/task-1');
    });

    test('renders the task priority label', () => {
        renderCard();

        expect(screen.getByText('CRITICAL')).toBeInTheDocument();
    });

    test('renders the assignee avatar with initials', () => {
        renderCard();

        expect(screen.getByText('SS')).toBeInTheDocument();
    });

    test('renders at most two tags and an overflow counter', () => {
        renderCard();

        expect(screen.getByText('urgent')).toBeInTheDocument();
        expect(screen.getByText('bug')).toBeInTheDocument();
        expect(screen.queryByText('backend')).not.toBeInTheDocument();
        expect(screen.getByText('+1')).toBeInTheDocument();
    });

    test('renders the due date in the ru-RU format', () => {
        renderCard();

        expect(screen.getByText('15.01.2020')).toBeInTheDocument();
    });

    test('renders related entity counters for subtasks and comments', () => {
        renderCard();

        const footer = document.querySelector('.task-footer');
        expect(within(footer).getByText('4')).toBeInTheDocument();
        expect(within(footer).getByText('7')).toBeInTheDocument();
    });

    test('does not crash and shows zero counters when metrics are missing', () => {
        const taskWithoutMetrics = { ...baseTask, metrics: undefined };
        renderCard(taskWithoutMetrics);

        expect(screen.getByRole('link', { name: 'Fix the login bug' })).toBeInTheDocument();
        const footer = document.querySelector('.task-footer');
        expect(within(footer).getAllByText('0')).toHaveLength(2);
    });
});
