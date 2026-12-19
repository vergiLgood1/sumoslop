import { apiClient } from '@/lib/api-client';

import type {
  ContainerCreateInput,
  ContainerDeleteResult,
  ContainerDeployment,
  ContainerTemplate
} from './types';

export const containerService = {
  async getTemplates(): Promise<ContainerTemplate[]> {
    const envelope = await apiClient.get<ContainerTemplate[]>('/container-templates');
    return envelope.data;
  },

  async getDeployments(): Promise<ContainerDeployment[]> {
    const envelope = await apiClient.get<ContainerDeployment[]>('/containers');
    return envelope.data;
  },

  async getDeployment(id: string): Promise<ContainerDeployment> {
    const envelope = await apiClient.get<ContainerDeployment>(`/containers/${id}`);
    return envelope.data;
  },

  async createDeployment(input: ContainerCreateInput): Promise<ContainerDeployment> {
    const envelope = await apiClient.post<ContainerDeployment>('/containers', input);
    return envelope.data;
  },

  async startDeployment(id: string): Promise<ContainerDeployment> {
    const envelope = await apiClient.post<ContainerDeployment>(`/containers/${id}/start`);
    return envelope.data;
  },

  async stopDeployment(id: string): Promise<ContainerDeployment> {
    const envelope = await apiClient.post<ContainerDeployment>(`/containers/${id}/stop`);
    return envelope.data;
  },

  async restartDeployment(id: string): Promise<ContainerDeployment> {
    const envelope = await apiClient.post<ContainerDeployment>(`/containers/${id}/restart`);
    return envelope.data;
  },

  async deleteDeployment(id: string): Promise<ContainerDeleteResult> {
    const envelope = await apiClient.delete<ContainerDeleteResult>(`/containers/${id}`);
    return envelope.data;
  }
};
