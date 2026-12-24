<?php

final class Destructured
{
    private string $first;
    private string $second;
    private array $third;

    public function both(array $pair): void
    {
        [$this->first, 'other' => [, $this->second]] = $pair;
    }

    public function offsets(array $pair): void
    {
        list($this->third['a'], $local) = $pair;
    }

    public function locals(array $pair): string
    {
        [$first, $second] = $pair;

        return $first . $second;
    }

    public function shared(array $pair): void
    {
        [&$this->first, $other] = $pair;
    }

    public function sharedFrom(): void
    {
        [&$first] = $this->third;
        $first = 1;
    }

    public function unnamed(array $pair, string $name): void
    {
        [$this->$name, $this->first] = $pair;
    }

    public function inLambda(array $pair): \Closure
    {
        return function () use ($pair): void {
            [$this->first, $this->second] = $pair;
        };
    }
}
