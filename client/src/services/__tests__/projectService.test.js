import { apiClient } from '../apiClient';
import { projectService } from '../projectService';

jest.mock('../apiClient', () => ({
    apiClient: {
        get: jest.fn(),
        post: jest.fn(),
        put: jest.fn(),
        delete: jest.fn(),
    },
}));

describe('projectService (smart board endpoints)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        apiClient.get.mockResolvedValue({ data: { ok: 'get' } });
        apiClient.post.mockResolvedValue({ data: { ok: 'post' } });
        apiClient.put.mockResolvedValue({ data: { ok: 'put' } });
        apiClient.delete.mockResolvedValue({ data: { ok: 'delete' } });
    });

    test('getBoard: GET /projects/:id/board and returns data', async () => {
        const result = await projectService.getBoard('p1');

        expect(apiClient.get).toHaveBeenCalledTimes(1);
        expect(apiClient.get).toHaveBeenCalledWith('/projects/p1/board');
        expect(result).toEqual({ ok: 'get' });
    });

    test('createLane: POST /projects/:id/lanes with payload', async () => {
        const payload = { title: 'High', color: '#ff0000', rule_condition: "priority = 'high'" };

        await projectService.createLane('p1', payload);

        expect(apiClient.post).toHaveBeenCalledTimes(1);
        expect(apiClient.post).toHaveBeenCalledWith('/projects/p1/lanes', payload);
    });

    test('updateLane: PUT /projects/:id/lanes/:laneId with payload', async () => {
        const payload = { title: 'Updated', rule_condition: "priority = 'low'" };

        await projectService.updateLane('p1', 'l1', payload);

        expect(apiClient.put).toHaveBeenCalledTimes(1);
        expect(apiClient.put).toHaveBeenCalledWith('/projects/p1/lanes/l1', payload);
    });

    test('reorderLanes: PUT /projects/:id/lanes/reorder with positions map', async () => {
        await projectService.reorderLanes('p1', ['l2', 'l3', 'l1']);

        expect(apiClient.put).toHaveBeenCalledTimes(1);
        expect(apiClient.put).toHaveBeenCalledWith('/projects/p1/lanes/reorder', {
            positions: { l2: 1, l3: 2, l1: 3 },
        });
    });

    test('reorderColumns: PUT /projects/:id/columns/reorder with positions map', async () => {
        const positions = { c1: 2, c2: 1 };

        await projectService.reorderColumns('p1', positions);

        expect(apiClient.put).toHaveBeenCalledTimes(1);
        expect(apiClient.put).toHaveBeenCalledWith('/projects/p1/columns/reorder', { positions });
    });

    test('updateTaskStatus: PUT /projects/:id/tasks/:taskId with status_id', async () => {
        await projectService.updateTaskStatus('p1', 't1', 's-done');

        expect(apiClient.put).toHaveBeenCalledTimes(1);
        expect(apiClient.put).toHaveBeenCalledWith('/projects/p1/tasks/t1', { status_id: 's-done' });
    });

});
