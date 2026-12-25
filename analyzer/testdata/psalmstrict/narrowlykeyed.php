<?php

namespace NarrowlyKeyed;

class Narrow
{
    /** @var array<string, int> */
    private array $levels = [];
    /** @var array<int> */
    private array $wide = [];

    /** @param array<mixed> $config */
    public function level(array $config): int
    {
        return $this->levels[$config['level'] ?? 'debug'] ??= 1;
    }
    /** @param array<mixed> $config */
    public function wide(array $config): int
    {
        return $this->wide[$config['level'] ?? 'debug'] ??= 1;
    }
    /** @param array<mixed> $config */
    public function held(array $config): int
    {
        $level = $config['level'] ?? 'debug';
        return $this->levels[$level] ??= 1;
    }
    /** @param array<mixed> $config */
    public function heldWide(array $config): int
    {
        $level = $config['level'] ?? 'debug';
        return $this->wide[$level] ??= 1;
    }
    /** @param array<mixed> $config */
    public function read(array $config): int
    {
        $level = $config['level'] ?? 'debug';
        return $this->levels[$level];
    }
}
