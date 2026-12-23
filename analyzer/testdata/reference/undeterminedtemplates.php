<?php

namespace Undeterminedtemplates;

/**
 * @template K of array-key
 * @template V
 */
class Col
{
    /** @param iterable<K, V>|null $items */
    public function __construct($items = [])
    {
        foreach ($items ?? [] as $i) {
            echo 1;
        }
    }

    /**
     * @param callable(V, K): bool $f
     * @return static
     */
    public function filter(callable $f)
    {
        return $this;
    }

    /** @return V */
    public function first()
    {
        throw new \Exception();
    }

    /**
     * @template R
     * @param (callable($this): mixed)|null $value
     * @param (callable($this): R)|null $cb
     * @return ($value is null ? Col<int, int> : $this|R)
     */
    public function unless($value = null, ?callable $cb = null)
    {
        return $this;
    }

    /**
     * @template R
     * @param (callable($this): R)|null $cb
     * @return $this|R
     */
    public function always(?callable $cb = null)
    {
        return $this;
    }
}

class U
{
    /** @var array */
    public $jobs = [];

    /** @param array $config */
    public function a($config, $loose, string $k): void
    {
        (new Col($config['x']))->filter(fn ($d) => $d->y);
        (new Col($config['x'] ?? []))->filter(fn ($d) => $d->y);
        (new Col($this->jobs[$k]))->filter(fn ($d) => $d->y);
        (new Col($loose))->filter(fn ($d) => $d->y);
        (new Col($config))->filter(fn ($d) => $d->y);
        (new Col($this->jobs))->filter(fn ($d) => $d->y);
        (new Col($config))->first()->y;
        (new Col($loose))->first()->y;
        (new Col([$loose]))->first()->y;
        (new Col([$config['x']]))->first()->y;
        (new Col([1, 2]))->always()->first();
        (new Col([1, 2]))->unless($k == null)->first();
        (new Col(require $k))->first()->y;
    }
}
