import * as React from 'react';
import { toast } from 'sonner';
import { Icons } from '@/components/icons';
import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { cn, formatBytes } from '@/lib/utils';
import { useFieldContext, useFieldInvalid, type BaseFieldProps } from '@/lib/form-context';

export function FileUploadField({
  label,
  description,
  required,
  maxSize = 5 * 1024 * 1024,
  maxFiles = 1,
  accept = '*/*'
}: BaseFieldProps & {
  maxSize?: number;
  maxFiles?: number;
  /** Input `accept` value; defaults to any file. */
  accept?: string;
}) {
  const field = useFieldContext<File[] | undefined>();
  const isInvalid = useFieldInvalid();

  return (
    <Field data-invalid={isInvalid}>
      <FieldLabel htmlFor={field.name}>
        {label}
        {required && ' *'}
      </FieldLabel>
      <FileUploader
        id={field.name}
        value={field.state.value}
        onValueChange={(files) => field.handleChange(files)}
        maxSize={maxSize}
        maxFiles={maxFiles}
        accept={accept}
        invalid={isInvalid}
      />
      {description && <FieldDescription>{description}</FieldDescription>}
      {isInvalid && <FieldError id={`${field.name}-error`} errors={field.state.meta.errors} />}
    </Field>
  );
}

/**
 * Minimal native-input replacement for the reference `FileUploader` (which the
 * Vite app does not ship): pick files, enforce size/count limits, list and
 * remove selections.
 */
function FileUploader({
  id,
  value,
  onValueChange,
  maxSize,
  maxFiles,
  accept,
  invalid
}: {
  id: string;
  value?: File[];
  onValueChange?: (files: File[]) => void;
  maxSize: number;
  maxFiles: number;
  accept: string;
  invalid?: boolean;
}) {
  const files = value ?? [];
  const isDisabled = files.length >= maxFiles;

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const selected = Array.from(e.target.files ?? []);
    e.target.value = '';

    if (selected.length === 0) return;
    if (files.length + selected.length > maxFiles) {
      toast.error(`Cannot upload more than ${maxFiles} file${maxFiles > 1 ? 's' : ''}`);
      return;
    }

    const accepted: File[] = [];
    selected.forEach((file) => {
      if (file.size > maxSize) {
        toast.error(`${file.name} exceeds the ${formatBytes(maxSize)} limit`);
      } else {
        accepted.push(file);
      }
    });

    if (accepted.length > 0) {
      onValueChange?.([...files, ...accepted]);
    }
  };

  return (
    <div className='flex flex-col gap-4'>
      <label
        htmlFor={id}
        className={cn(
          'group border-muted-foreground/25 hover:bg-muted/25 relative grid h-40 w-full cursor-pointer place-items-center rounded-lg border-2 border-dashed px-5 py-2.5 text-center transition',
          'ring-offset-background focus-within:ring-ring focus-within:ring-2 focus-within:ring-offset-2 focus-visible:outline-hidden',
          isDisabled && 'pointer-events-none opacity-60',
          invalid && 'border-destructive'
        )}
      >
        <input
          id={id}
          name={id}
          type='file'
          multiple={maxFiles > 1}
          accept={accept}
          disabled={isDisabled}
          onChange={handleChange}
          aria-invalid={invalid}
          className='sr-only'
        />
        <div className='flex flex-col items-center justify-center gap-4 sm:px-5'>
          <div className='rounded-full border border-dashed p-3'>
            <Icons.upload className='text-muted-foreground size-7' aria-hidden='true' />
          </div>
          <div className='space-y-px'>
            <p className='text-muted-foreground font-medium'>
              Drag {`'n'`} drop files here, or click to select files
            </p>
            <p className='text-muted-foreground/70 text-sm'>
              You can upload
              {maxFiles > 1
                ? ` ${maxFiles} files (up to ${formatBytes(maxSize)} each)`
                : ` a file with ${formatBytes(maxSize)}`}
            </p>
          </div>
        </div>
      </label>

      {files.length > 0 && (
        <div className='space-y-3 px-1'>
          {files.map((file, index) => (
            <div key={`${file.name}-${index}`} className='flex items-center gap-4'>
              <div className='min-w-0 flex-1'>
                <p className='text-foreground/80 truncate text-sm font-medium'>{file.name}</p>
                <p className='text-muted-foreground text-xs'>{formatBytes(file.size)}</p>
              </div>
              <Button
                type='button'
                variant='ghost'
                size='icon'
                onClick={() => onValueChange?.(files.filter((_, i) => i !== index))}
                className='size-8 rounded-full'
              >
                <Icons.close className='text-muted-foreground' />
                <span className='sr-only'>Remove file</span>
              </Button>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}