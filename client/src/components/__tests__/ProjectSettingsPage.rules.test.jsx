import React from 'react';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Routes, Route } from 'react-router-dom';
import ProjectSettingsPage from '../ProjectSettingsPage';
import { ToastProvider } from '../../contexts/ToastContext';
import { projectService } from '../../services/projectService';

jest.mock('../../services/projectService', () => ({
    projectService: {
        getProjectDetails: jest.fn(),
        getProjectMembers: jest.fn(),
    },
}));

const baseProject = {
    id: 'p1',
    name: 'Test Project',
    description: 'Project used by tests',
    statuses: [{ id: 's1', name: 'To Do', status_type: 'todo', color: '#111111' }],
    columns: [{ id: 'c1', status_id: 's1', position: 1 }],
    tags: [],
    lanes: [],
};

const renderSettings = async (lanes = []) => {
    projectService.getProjectDetails.mockResolvedValue({ ...baseProject, lanes });
    projectService.getProjectMembers.mockResolvedValue([]);

    const view = render(
        <MemoryRouter initialEntries={['/projects/p1/settings']}>
            <Routes>
                <Route
                    path="/projects/:projectId/settings"
                    element={
                        <ToastProvider>
                            <ProjectSettingsPage user={{ id: 'u1' }} />
                        </ToastProvider>
                    }
                />
            </Routes>
        </MemoryRouter>
    );

    const workflowButton = await screen.findByRole('button', { name: /workflow/i });
    await userEvent.click(workflowButton);
    await userEvent.click(screen.getByRole('button', { name: /smart lanes/i }));

    return view;
};

const checkRule = async (rule) => {
    const input = screen.getByPlaceholderText(/Rule \(e\.g\., priority = high\)/i);
    await userEvent.clear(input);
    if (rule) {
        await userEvent.type(input, rule);
    }
    await userEvent.click(screen.getByRole('button', { name: /test rule/i }));
};

describe('Client-side DSL validation (ProjectSettingsPage public behaviour)', () => {
    test('accepts a valid simple condition', async () => {
        await renderSettings();
        await checkRule("priority = 'high'");

        expect(await screen.findByText('Rule syntax is valid!')).toBeInTheDocument();
    });

    test('accepts a valid logical expression with balanced parentheses', async () => {
        await renderSettings();
        await checkRule("(priority = 'critical' OR priority = 'high') AND is_overdue = false");

        expect(await screen.findByText('Rule syntax is valid!')).toBeInTheDocument();
    });

    test('rejects empty input', async () => {
        await renderSettings();
        await checkRule('');

        expect(await screen.findByText('Rule cannot be empty')).toBeInTheDocument();
    });

    test('rejects unbalanced parentheses', async () => {
        await renderSettings();
        await checkRule('(priority = high AND is_overdue = true');

        expect(await screen.findByText('Unbalanced parentheses')).toBeInTheDocument();
    });

    test('rejects an unknown attribute', async () => {
        await renderSettings();
        await checkRule('bogus_field = value');

        expect(await screen.findByText('Unknown field: bogus_field')).toBeInTheDocument();
    });

    test('rejects a malformed expression without operator and value', async () => {
        await renderSettings();
        await checkRule('priority');

        expect(
            await screen.findByText('Invalid rule format. Example: priority = critical')
        ).toBeInTheDocument();
    });

    test('accepts a valid is_null condition without a value', async () => {
        await renderSettings();
        await checkRule('description is_null');

        expect(await screen.findByText('Rule syntax is valid!')).toBeInTheDocument();
    });
});

describe('AST -> DSL restoration (buildRuleString via ProjectSettingsPage)', () => {
    test('restores simple, numeric, boolean and null conditions', async () => {
        await renderSettings([
            { id: 'l1', title: 'Simple', color: '#ef4444', position: 1, description: '', rule_condition: { field: 'priority', operator: '=', value: 'high' } },
            { id: 'l2', title: 'Numeric', color: '#f97316', position: 2, description: '', rule_condition: { field: 'age_days', operator: '>', value: 5 } },
            { id: 'l3', title: 'Boolean', color: '#3b82f6', position: 3, description: '', rule_condition: { field: 'is_overdue', operator: '=', value: true } },
            { id: 'l4', title: 'Null', color: '#10b981', position: 4, description: '', rule_condition: { field: 'description', operator: 'is_null' } },
        ]);

        expect(await screen.findByText("priority = 'high'")).toBeInTheDocument();
        expect(screen.getByText('age_days > 5')).toBeInTheDocument();
        expect(screen.getByText('is_overdue = true')).toBeInTheDocument();
        expect(screen.getByText('description is_null')).toBeInTheDocument();
    });

    test('restores a logical AND expression', async () => {
        await renderSettings([
            {
                id: 'l1',
                title: 'AND',
                color: '#ef4444',
                position: 1,
                description: '',
                rule_condition: {
                    logic: 'AND',
                    condition_1: { field: 'priority', operator: '=', value: 'high' },
                    condition_2: { field: 'is_overdue', operator: '=', value: false },
                },
            },
        ]);

        expect(
            await screen.findByText("priority = 'high' AND is_overdue = false")
        ).toBeInTheDocument();
    });

    test('restores an OR expression and keeps braces when is_braced is set', async () => {
        await renderSettings([
            {
                id: 'l1',
                title: 'OR',
                color: '#ef4444',
                position: 1,
                description: '',
                rule_condition: {
                    logic: 'OR',
                    is_braced: true,
                    condition_1: { field: 'priority', operator: '=', value: 'critical' },
                    condition_2: { field: 'priority', operator: '=', value: 'high' },
                },
            },
        ]);

        expect(
            await screen.findByText("(priority = 'critical' OR priority = 'high')")
        ).toBeInTheDocument();
    });

    test('restores nested logical expressions', async () => {
        await renderSettings([
            {
                id: 'l1',
                title: 'Nested',
                color: '#ef4444',
                position: 1,
                description: '',
                rule_condition: {
                    logic: 'AND',
                    condition_1: {
                        logic: 'OR',
                        is_braced: true,
                        condition_1: { field: 'priority', operator: '=', value: 'critical' },
                        condition_2: { field: 'priority', operator: '=', value: 'high' },
                    },
                    condition_2: { field: 'is_overdue', operator: '=', value: false },
                },
            },
        ]);

        expect(
            await screen.findByText(
                "(priority = 'critical' OR priority = 'high') AND is_overdue = false"
            )
        ).toBeInTheDocument();
    });

    test('restores a negated condition as a DSL NOT expression', async () => {
        await renderSettings([
            {
                id: 'l1',
                title: 'Negated',
                color: '#ef4444',
                position: 1,
                description: '',
                rule_condition: {
                    is_not: true,
                    condition_1: { field: 'priority', operator: '=', value: 'high' },
                },
            },
        ]);

        expect(await screen.findByText("NOT (priority = 'high')")).toBeInTheDocument();
    });

    test('restores a list value using a server-valid list operator', async () => {
        await renderSettings([
            {
                id: 'l1',
                title: 'List',
                color: '#ef4444',
                position: 1,
                description: '',
                rule_condition: { field: 'tags', operator: 'contains_any', value: ['urgent', 'bug'] },
            },
        ]);

        expect(await screen.findByText("tags contains_any ('urgent', 'bug')")).toBeInTheDocument();
    });

    test('opens a saved rule for editing with the restored DSL value', async () => {
        const { container } = await renderSettings([
            {
                id: 'l1',
                title: 'Editable negation',
                color: '#ef4444',
                position: 1,
                description: '',
                rule_condition: {
                    is_not: true,
                    condition_1: { field: 'priority', operator: '=', value: 'high' },
                },
            },
        ]);

        const laneItem = within(container).getByText('Editable negation').closest('div[class*="laneItem"]');
        expect(laneItem).not.toBeNull();

        const buttons = within(laneItem).getAllByRole('button');
        await userEvent.click(buttons[2]);

        expect(within(laneItem).getByDisplayValue("NOT (priority = 'high')")).toBeInTheDocument();
    });
});
