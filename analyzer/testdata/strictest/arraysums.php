<?php

declare(strict_types=1);

namespace ArraySums;

/** @return array<string> */
function family(string $class): array
{
    return class_parents($class) + class_implements($class) + [$class];
}

/** @return array<string> */
function traits(string $class): array
{
    $all = [$class];
    $all += class_uses($class);

    return $all;
}

/** @param array<string, true> $excluded */
function autowired(string $class, mixed $by, array $excluded): int
{
    $found = 0;
    foreach (class_parents($class) + [$class] as $parent) {
        if (is_a($parent, $by, allow_string: true) && !isset($excluded[$parent])) {
            $excluded[$parent] = true;
            $found++;
        }
    }

    return $found;
}

/**
 * @param array<string>|callable $either
 * @return array<string>
 */
function hidden(array|callable $either): array
{
    return $either + ['a'];
}

/**
 * @param array<int>|false $some
 * @return array<string>
 */
function wrong(array|false $some): array
{
    return $some + [1];
}

final class Excluded
{
    /** @var array<class-string, class-string> */
    private array $classes = [];

    /** @param class-string $class */
    public function add(string $class): void
    {
        $this->classes += class_parents($class) + class_implements($class) + [$class => $class];
    }

    /** @return array<class-string, class-string> */
    public function all(): array
    {
        return $this->classes;
    }
}
