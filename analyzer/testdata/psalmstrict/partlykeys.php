<?php

namespace PartlyKeys;

class Levels
{
    /** @var array<int> */
    private array $levels = ['debug' => 100, 'error' => 400];

    /** @param array<mixed> $config */
    public function tested(array $config): int
    {
        $level = $config['level'] ?? 'debug';
        if (isset($this->levels[$level])) {
            return $this->levels[$level];
        }

        return 0;
    }

    /** @param array<mixed> $config */
    public function read(array $config): int
    {
        return $this->levels[$config['level'] ?? 'debug'];
    }

    /** @param array<mixed> $config */
    public function forget(array $config): void
    {
        $level = $config['level'] ?? 'debug';
        unset($this->levels[$level]);
    }

    /** @param array<mixed> $config */
    public function whollyUnknown(array $config): int
    {
        return $this->levels[$config['level']];
    }

    /** @param array<mixed> $config */
    public function write(array $config): void
    {
        $level = $config['level'] ?? 'debug';
        $this->levels[$level] = 1;
        echo $this->levels[$level];
    }

    /** @param array<string> $names */
    public function known(array $names): int
    {
        return $this->levels[$names['level'] ?? 'debug'];
    }
}

/**
 * @param array<mixed> $config
 * @param array<string, int>|int $levels
 */
function either(array $config, array|int $levels): int
{
    $level = $config['level'] ?? 'debug';

    return $levels[$level] ?? 0;
}

/**
 * @param array<mixed> $config
 * @param array<int>|int $levels
 */
function anyKeyed(array $config, array|int $levels): int
{
    $level = $config['level'] ?? 'debug';

    return $levels[$level] ?? 0;
}
