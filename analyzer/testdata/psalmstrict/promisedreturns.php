<?php

namespace PromisedReturns;

interface Source
{
    public function get(string $key): mixed;
}

final class Reader
{
    /**
     * @template T
     * @param T $like
     * @return T
     */
    public function same($like, Source $source)
    {
        return $source->get('same');
    }

    /**
     * @template T
     * @param T $like
     * @return T|mixed
     */
    public function widened($like, Source $source)
    {
        return $source->get('widened');
    }

    /**
     * @template T of object
     * @param class-string<T>|string $id
     * @return ($id is class-string<T> ? T : mixed)
     */
    public function make(string $id, Source $source)
    {
        return $source->get($id);
    }

    /**
     * @template T of object
     * @param class-string<T>|string $id
     * @return ($id is class-string<T> ? T : mixed)
     */
    public function handed(string $id, Source $source)
    {
        return $this->make($id, $source);
    }

    /** @return ($id is null ? array<string, mixed> : mixed) */
    public function option(?string $id, Source $source)
    {
        return $id === null ? ['source' => $source] : $source->get($id);
    }

    /** @return ($id is null ? mixed : mixed) */
    public function either(?string $id, Source $source)
    {
        return $source->get($id ?? 'either');
    }

    /** @return mixed */
    public function any(Source $source)
    {
        return $source->get('any');
    }
}
