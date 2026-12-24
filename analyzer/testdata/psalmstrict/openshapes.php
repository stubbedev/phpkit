<?php

namespace OpenShapes;

/** @psalm-type Known = array{a: int} */
class Options
{
    /** @var array{a: int}&array<string, mixed> */
    private array $held = ['a' => 1, 'b' => 2];

    /** @return array{a: int}&array<string, mixed> */
    public function extra(): array
    {
        return ['a' => 1, 'b' => 'x'];
    }

    /** @return array<string, mixed>&array{a: int} */
    public function swapped(): array
    {
        return ['a' => 1, 'b' => 'x'];
    }

    /** @return Known&array<string, mixed> */
    public function aliased(): array
    {
        return ['a' => 1, 'b' => ['c' => 2]];
    }

    /** @return array{a: int}&array<string, mixed> */
    public function wrongValue(): array
    {
        return ['a' => 'x', 'b' => 'x'];
    }

    /** @return array{a: int}&array<string, mixed> */
    public function missing(): array
    {
        return ['b' => 'x'];
    }

    /** @return Known&array<string, mixed> */
    public function aliasMissing(): array
    {
        return ['b' => 2];
    }

    /** @param array{a: int}&array<string, mixed> $options */
    public function hold(array $options): void
    {
        $this->held = $options;
        $this->held = ['a' => 1, 'c' => 1];
        $this->held = ['c' => 1];
    }

    public function pass(): int
    {
        $this->hold(['a' => 1, 'b' => 'x']);
        $this->hold(['b' => 'x']);

        return $this->held['a'];
    }

    /** @return array{a: int}&array<string, int> */
    public function wrongRest(): array
    {
        return ['a' => 1, 'b' => 'x'];
    }

    /** @return array{a: int}&array<string, mixed> */
    public function wrongKey(): array
    {
        return ['a' => 1, 3 => 'x'];
    }

    /** @return array{a: int} */
    public function sealed(): array
    {
        return ['a' => 1, 'b' => 'x'];
    }
}
