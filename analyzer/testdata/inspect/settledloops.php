<?php

namespace Inspect\SettledLoops;

/** @param list<callable(): bool> $steps */
function steppedBack(array $steps): int
{
    $index = 0;
    $back = false;
    while ($index < count($steps)) {
        if ($back && $index > 0) {
            $index--;
            continue;
        }
        $back = $steps[$index]();
        $back ? $index-- : $index++;
    }

    return $index;
}

/**
 * @param array<string, list<array{method?: scalar}>> $tagged
 * @return array<string, list<scalar>>
 */
function grouped(array $tagged): array
{
    $methods = [];
    foreach ($tagged as $id => $tags) {
        foreach ($tags as $attributes) {
            if (!isset($attributes['method'])) {
                throw new \RuntimeException($id);
            }
            if (!isset($methods[$id])) {
                $methods[$id] = [];
            }
            $methods[$id][] = $attributes['method'];
        }
    }

    return $methods;
}

class Watcher
{
    public function start(): void {}
}

final class Signals
{
    /** @var array<string, Watcher>|null */
    private static ?array $active = null;
    /** @var array<string, Watcher> */
    private array $signals = [];

    public function __construct()
    {
        if (self::$active === null) {
            self::$active = &$this->signals;
        }
    }

    public function run(): void
    {
        self::$active = &$this->signals;
        foreach ($this->signals as $signal) {
            $signal->start();
        }
    }
}
