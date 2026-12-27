<?php

namespace UnsignedClosures;

final class Factories
{
    /** @var array<string, \Closure(): object> */
    public array $made = [];

    /** @var (\Closure(int): string)|null */
    public ?\Closure $label = null;

    public function add(string $name, object $service, mixed $other): void
    {
        if ($service instanceof \Closure) {
            $this->made[$name] = $service;
            $this->label = $service;
            $this->take([$service]);
        }
        if ($other instanceof \Closure) {
            $this->made['x'] = $other;
        }
        if ($service instanceof \Countable) {
            $this->made[$name] = $service;
        }
    }

    /** @param list<\Closure(): object> $closures */
    private function take(array $closures): void
    {
        foreach ($closures as $closure) {
            $closure();
        }
    }
}
