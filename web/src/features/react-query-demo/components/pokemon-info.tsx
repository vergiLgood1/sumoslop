import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';

import { Icons } from '@/components/icons';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
  CardFooter
} from '@/components/ui/card';
import { Progress } from '@/components/ui/progress';
import { pokemonQueries } from '../api/queries';

import { PokemonSkeleton } from './pokemon-skeleton';

const POKEMON_IDS = [25, 1, 4, 7, 6, 150, 133, 39, 143, 94];

export function PokemonInfo() {
  const [pokemonId, setPokemonId] = useState(25);
  const { data, isPending, isError, refetch } = useQuery(pokemonQueries.detail(pokemonId));

  if (isPending) return <PokemonSkeleton />;

  const selector = (
    <Card>
      <CardHeader>
        <CardTitle>Pick a Pokemon</CardTitle>
        <CardDescription>
          Each selection triggers <code>useQuery</code> — cached results are instant, new fetches
          show the loading skeleton.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <div className='flex flex-wrap gap-2'>
          {POKEMON_IDS.map((id) => (
            <Button
              key={id}
              variant={pokemonId === id ? 'default' : 'outline'}
              size='sm'
              onClick={() => setPokemonId(id)}
            >
              #{id}
            </Button>
          ))}
        </div>
      </CardContent>
    </Card>
  );

  if (isError || !data) {
    return (
      <div className='space-y-6'>
        {selector}
        <Card>
          <CardHeader>
            <CardTitle className='flex items-center gap-2'>
              <Icons.alertCircle className='text-destructive h-5 w-5' />
              Couldn’t load #{pokemonId}
            </CardTitle>
            <CardDescription>
              The PokéAPI request failed. Check your connection and try again.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button variant='outline' size='sm' onClick={() => refetch()}>
              <Icons.spinner />
              Try again
            </Button>
          </CardContent>
        </Card>
      </div>
    );
  }

  return (
    <div className='space-y-6'>
      {selector}

      <Card>
        <CardHeader>
          <div className='flex items-center gap-3'>
            <CardTitle className='capitalize'>{data.name}</CardTitle>
            <div className='flex gap-1'>
              {data.types.map(({ type }) => (
                <Badge key={type.name} variant='secondary'>
                  {type.name}
                </Badge>
              ))}
            </div>
          </div>
          <CardDescription>
            Height: {data.height / 10}m &middot; Weight: {data.weight / 10}kg
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className='flex flex-col items-center gap-6 sm:flex-row'>
            <img
              src={data.sprites.front_shiny}
              alt={data.name}
              width={160}
              height={160}
              className='bg-muted/50 rounded-lg'
            />
            <div className='flex-1 space-y-3'>
              {data.stats.map((s) => (
                <div key={s.stat.name} className='space-y-1'>
                  <div className='flex justify-between text-sm'>
                    <span className='text-muted-foreground capitalize'>{s.stat.name}</span>
                    <span className='font-medium'>{s.base_stat}</span>
                  </div>
                  <Progress value={Math.min(s.base_stat, 150) / 1.5} />
                </div>
              ))}
            </div>
          </div>
        </CardContent>
        <CardFooter>
          <p className='text-muted-foreground text-xs'>
            Data from PokeAPI &middot; Fetched on the client with TanStack Query
          </p>
        </CardFooter>
      </Card>
    </div>
  );
}