<?php

namespace Unknownitems;

/** @template K of array-key
 *  @template V */
interface Arr
{
    /** @return array<K, V> */
    public function toArray(): array;
}

/**
 * @template K of array-key
 * @template-covariant V
 */
class Col
{
    /** @var array<K, V> */
    protected $items = [];

    /** @param Arr<K, V>|iterable<K, V>|null $items */
    public function __construct($items = [])
    {
        var_dump($items);
    }

    /**
     * @param (callable(V, K): bool)|null $f
     * @return static
     */
    public function filter(?callable $f = null)
    {
        return $this;
    }

    /**
     * @template R
     * @param callable(V, K): R $f
     * @return static<K, R>
     */
    public function map(callable $f)
    {
        throw new \Exception();
    }

    /** @return V|null */
    public function first()
    {
        throw new \Exception();
    }
}

class U
{
    /** @var array */
    protected $jobs = [];

    /** @param array $config */
    public function a($config, string $k): void
    {
        (new Col($config['x']))->filter(fn ($d) => $d->y);
        (new Col($config['x'] ?? []))->map(fn ($d) => $d->y);
        (new Col($this->jobs[$k]))->filter(fn ($d) => $d['y'] === 1);
        (new Col($this->jobs[$k]))->map(function ($d) { return $d['y']; });
        (new Col($this->jobs[$k] ?? []))->filter(fn ($d) => $d['y'] === 1);
        (new Col($config['x']))->first()->y;
        (new Col($config['x'] ?? []))->first()->y;
        echo '  ' . (new Col(require $k))->first();
    }
}
