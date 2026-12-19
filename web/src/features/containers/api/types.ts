/** Wire shapes for the console Container Deployment endpoints. */

export type ContainerStatus = 'creating' | 'running' | 'stopped' | 'failed';

export type ContainerTemplate = {
  id: string;
  display_name: string;
  description: string;
  image: string;
  container_port: number | null;
  default_cpu_millis: number;
  default_memory_mb: number;
  is_active: boolean;
};

export type ContainerDeployment = {
  id: string;
  name: string;
  template_id: string;
  template_display_name: string;
  image: string;
  status: ContainerStatus;
  failure_code: string | null;
  cpu_millis: number;
  memory_mb: number;
  container_port: number | null;
  host_port: number | null;
  access_url: string | null;
  created_at: string;
  updated_at: string;
  started_at: string | null;
  stopped_at: string | null;
};

export type ContainerCreateInput = {
  name: string;
  template_id: string;
  cpu_millis?: number;
  memory_mb?: number;
};

export type ContainerDeleteResult = {
  id: string;
  deleted: boolean;
};
