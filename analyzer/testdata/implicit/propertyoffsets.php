<?php

namespace PropertyOffsets;

final class Optimizer
{
    /** @var array<string, mixed> */
    private array $optimized = [];

    /** @return array<mixed> */
    public function optimize(string $eventName): array
    {
        $this->optimized[$eventName] = [];
        $closure = &$this->optimized[$eventName][];
        $closure = static fn (): int => 1;

        return $this->optimized[$eventName];
    }
}
