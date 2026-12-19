import { afterEach, describe, expect, it, vi } from 'vitest';

import { containerService } from './service';

function mockFetch(payload: unknown, status = 200) {
  const fetchMock = vi.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    json: async () => payload
  });
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

const template = {
  id: 'nginx',
  display_name: 'Nginx Web Server',
  description: 'Web server statis',
  image: 'nginx:1.27-alpine',
  container_port: 80,
  default_cpu_millis: 250,
  default_memory_mb: 128,
  is_active: true
};

const deployment = {
  id: 'c1',
  name: 'web-saya',
  template_id: 'nginx',
  template_display_name: 'Nginx Web Server',
  image: 'nginx:1.27-alpine',
  status: 'running',
  failure_code: null,
  cpu_millis: 250,
  memory_mb: 128,
  container_port: 80,
  host_port: 18080,
  access_url: 'http://localhost:18080',
  created_at: '2026-12-19T00:00:00Z',
  updated_at: '2026-12-19T00:00:00Z',
  started_at: '2026-12-19T00:00:00Z',
  stopped_at: null
};

describe('containerService', () => {
  it('lists templates and deployments with credentials', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: [template] });
    const templates = await containerService.getTemplates();
    expect(templates).toHaveLength(1);
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toContain('/container-templates');
    expect(init.method).toBe('GET');
    expect(init.credentials).toBe('include');

    fetchMock.mockResolvedValueOnce({
      ok: true,
      status: 200,
      json: async () => ({ success: true, time: 't', data: [deployment] })
    });
    const deployments = await containerService.getDeployments();
    expect(deployments[0].access_url).toBe('http://localhost:18080');
    const [listUrl, listInit] = fetchMock.mock.calls[1];
    expect(listUrl).toContain('/containers');
    expect(listInit.method).toBe('GET');
    expect(listInit.credentials).toBe('include');
  });

  it('gets one deployment by id', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: deployment });
    const got = await containerService.getDeployment('c1');
    expect(got.name).toBe('web-saya');
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toContain('/containers/c1');
    expect(init.method).toBe('GET');
    expect(init.credentials).toBe('include');
  });

  it('creates a deployment with a JSON body', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: deployment }, 201);
    const created = await containerService.createDeployment({
      name: 'web-saya',
      template_id: 'nginx',
      cpu_millis: 500,
      memory_mb: 256
    });
    expect(created.id).toBe('c1');
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toContain('/containers');
    expect(init.method).toBe('POST');
    expect(init.credentials).toBe('include');
    expect(JSON.parse(init.body)).toEqual({
      name: 'web-saya',
      template_id: 'nginx',
      cpu_millis: 500,
      memory_mb: 256
    });
  });

  it('runs start, stop, and restart lifecycle calls', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: deployment });
    await containerService.startDeployment('c1');
    await containerService.stopDeployment('c1');
    await containerService.restartDeployment('c1');
    const calls = fetchMock.mock.calls.map(([url, init]) => [String(url), init.method]);
    expect(calls).toEqual([
      [expect.stringContaining('/containers/c1/start'), 'POST'],
      [expect.stringContaining('/containers/c1/stop'), 'POST'],
      [expect.stringContaining('/containers/c1/restart'), 'POST']
    ]);
  });

  it('deletes a deployment and returns the delete result', async () => {
    const fetchMock = mockFetch({
      success: true,
      time: 't',
      data: { id: 'c1', deleted: true }
    });
    const result = await containerService.deleteDeployment('c1');
    expect(result).toEqual({ id: 'c1', deleted: true });
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toContain('/containers/c1');
    expect(init.method).toBe('DELETE');
    expect(init.credentials).toBe('include');
  });

  it('surfaces API errors with status and fields', async () => {
    mockFetch(
      {
        success: false,
        time: 't',
        message: 'data tidak valid',
        errors: { name: 'nama tidak valid' }
      },
      422
    );
    await expect(
      containerService.createDeployment({ name: 'Bad', template_id: 'nginx' })
    ).rejects.toMatchObject({ status: 422, fields: { name: 'nama tidak valid' } });
  });
});
