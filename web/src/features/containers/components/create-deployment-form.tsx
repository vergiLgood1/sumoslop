import { useEffect, useState } from 'react';

import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { LoadingButton } from '@/components/ui/loading-button';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue
} from '@/components/ui/select';

import type { ContainerCreateInput, ContainerTemplate } from '../api/types';

const NAME_PATTERN = /^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$/;
const CPU_PRESETS = [250, 500, 1000, 2000];
const MEMORY_PRESETS = [128, 256, 512, 1024, 2048];

export type CreateDeploymentFormProps = {
  templates: ContainerTemplate[];
  defaultTemplateId?: string | null;
  onSubmit: (input: ContainerCreateInput) => void;
  isPending?: boolean;
  error?: string | null;
  fieldErrors?: Record<string, string>;
};

function initialTemplate(templates: ContainerTemplate[], defaultTemplateId?: string | null) {
  return templates.find((template) => template.id === defaultTemplateId) ?? templates[0];
}

function optionsWithDefaults(presets: number[], fallback?: number, current?: number) {
  const values = new Set(presets);
  if (fallback && Number.isFinite(fallback)) values.add(fallback);
  if (current && Number.isFinite(current)) values.add(current);
  return Array.from(values).sort((a, b) => a - b);
}

export function CreateDeploymentForm({
  templates,
  defaultTemplateId,
  onSubmit,
  isPending,
  error,
  fieldErrors
}: CreateDeploymentFormProps) {
  const initial = initialTemplate(templates, defaultTemplateId);
  const [name, setName] = useState('');
  const [nameError, setNameError] = useState<string | null>(null);
  const [templateId, setTemplateId] = useState(initial?.id ?? '');
  const [cpuMillis, setCpuMillis] = useState(initial?.default_cpu_millis ?? 250);
  const [memoryMb, setMemoryMb] = useState(initial?.default_memory_mb ?? 128);

  const selectedTemplate = templates.find((template) => template.id === templateId) ?? initial;

  useEffect(() => {
    if (templates.length === 0) return;
    if (templates.some((template) => template.id === templateId)) return;
    const next = initialTemplate(templates, defaultTemplateId);
    if (!next) return;
    setTemplateId(next.id);
    setCpuMillis(next.default_cpu_millis);
    setMemoryMb(next.default_memory_mb);
  }, [templates, defaultTemplateId, templateId]);

  const cpuOptions = optionsWithDefaults(
    CPU_PRESETS,
    selectedTemplate?.default_cpu_millis,
    cpuMillis
  );
  const memoryOptions = optionsWithDefaults(
    MEMORY_PRESETS,
    selectedTemplate?.default_memory_mb,
    memoryMb
  );
  const noTemplates = templates.length === 0;

  function handleTemplateChange(value: string | null) {
    if (!value) return;
    const next = templates.find((template) => template.id === value);
    if (!next) return;
    setTemplateId(next.id);
    setCpuMillis(next.default_cpu_millis);
    setMemoryMb(next.default_memory_mb);
  }

  return (
    <Card className='max-w-2xl'>
      <CardContent className='pt-6'>
        <form
          className='space-y-5'
          noValidate
          onSubmit={(event) => {
            event.preventDefault();
            const trimmed = name.trim();
            if (!NAME_PATTERN.test(trimmed)) {
              setNameError('Nama 3-40 karakter');
              return;
            }
            setNameError(null);
            onSubmit({
              name: trimmed,
              template_id: templateId,
              cpu_millis: cpuMillis,
              memory_mb: memoryMb
            });
          }}
        >
          <div className='space-y-1.5'>
            <Label htmlFor='deployment-name'>Nama</Label>
            <Input
              id='deployment-name'
              placeholder='web-saya'
              value={name}
              disabled={isPending}
              aria-invalid={Boolean(nameError || fieldErrors?.name)}
              onChange={(event) => {
                setName(event.target.value);
                if (nameError) setNameError(null);
              }}
            />
            {nameError && <p className='text-destructive text-xs'>{nameError}</p>}
            {!nameError && fieldErrors?.name && (
              <p className='text-destructive text-xs'>{fieldErrors.name}</p>
            )}
          </div>

          <div className='space-y-1.5'>
            <Label htmlFor='deployment-template'>Template</Label>
            <Select
              items={templates.map((template) => ({
                value: template.id,
                label: template.display_name
              }))}
              value={templateId || null}
              onValueChange={handleTemplateChange}
              disabled={noTemplates || isPending}
            >
              <SelectTrigger
                id='deployment-template'
                className='w-full'
                aria-label='Template'
                aria-invalid={Boolean(fieldErrors?.template_id)}
              >
                <SelectValue placeholder='Pilih template' />
              </SelectTrigger>
              <SelectContent>
                {templates.map((template) => (
                  <SelectItem key={template.id} value={template.id}>
                    {template.display_name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            {fieldErrors?.template_id && (
              <p className='text-destructive text-xs'>{fieldErrors.template_id}</p>
            )}
          </div>

          <div className='grid gap-4 sm:grid-cols-2'>
            <div className='space-y-1.5'>
              <Label htmlFor='deployment-cpu'>CPU</Label>
              <Select
                items={cpuOptions.map((value) => ({
                  value: String(value),
                  label: `${value} mCPU`
                }))}
                value={String(cpuMillis)}
                onValueChange={(value) => {
                  if (value) setCpuMillis(Number(value));
                }}
                disabled={isPending}
              >
                <SelectTrigger id='deployment-cpu' className='w-full' aria-label='CPU'>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {cpuOptions.map((value) => (
                    <SelectItem key={value} value={String(value)}>
                      {value} mCPU
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              {fieldErrors?.cpu_millis && (
                <p className='text-destructive text-xs'>{fieldErrors.cpu_millis}</p>
              )}
            </div>

            <div className='space-y-1.5'>
              <Label htmlFor='deployment-memory'>Memori</Label>
              <Select
                items={memoryOptions.map((value) => ({
                  value: String(value),
                  label: `${value} MB`
                }))}
                value={String(memoryMb)}
                onValueChange={(value) => {
                  if (value) setMemoryMb(Number(value));
                }}
                disabled={isPending}
              >
                <SelectTrigger id='deployment-memory' className='w-full' aria-label='Memori'>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {memoryOptions.map((value) => (
                    <SelectItem key={value} value={String(value)}>
                      {value} MB
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              {fieldErrors?.memory_mb && (
                <p className='text-destructive text-xs'>{fieldErrors.memory_mb}</p>
              )}
            </div>
          </div>

          {noTemplates && (
            <p className='text-muted-foreground text-sm'>Belum ada template container aktif.</p>
          )}

          {error && (
            <Alert variant='destructive'>
              <AlertDescription>{error}</AlertDescription>
            </Alert>
          )}

          <div className='flex flex-wrap justify-end gap-2'>
            <Button
              type='button'
              variant='outline'
              disabled={isPending}
              onClick={() => {
                setName('');
                setNameError(null);
              }}
            >
              Reset
            </Button>
            <LoadingButton type='submit' loading={isPending} disabled={noTemplates}>
              Deploy container
            </LoadingButton>
          </div>
        </form>
      </CardContent>
    </Card>
  );
}
