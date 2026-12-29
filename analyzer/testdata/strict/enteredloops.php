<?php

declare(strict_types=1);

namespace EnteredLoops;

/** @param array<mixed> $config */
function given(array $config): int
{
    return count($config);
}

/** @param array<int>|null $list */
function nullable(?array $list): int
{
    foreach ($list as $item) {
        return given($list);
    }
    return given($list);
}

/** @param list<int>|int $list */
function either(array|int $list): int
{
    foreach ($list as $item) {
        return $list[0];
    }
    return 0;
}

/** @param array<mixed>|bool|int|float|string|null $config */
function within(array|bool|int|float|string|null $config): int
{
    foreach ($config['names'] as $name) {
        return given($config);
    }
    return given($config);
}

/** @param array<mixed>|\UnitEnum|null $config */
function setting(array|\UnitEnum|null $config): int
{
    foreach ($config['names'] as $name) {
        return isset($config['first']) ? count($config['first']) : given($config);
    }
    return 0;
}

/** @param array<mixed>|\ArrayObject<string, mixed> $config */
function offsets(array|\ArrayObject $config): int
{
    foreach ($config['names'] as $name) {
        return given($config);
    }
    return 0;
}

enum Setting
{
    case First;
}

/** @param array<string, array<string, list<int>>|string>|null $config */
function nested(?array $config): int
{
    foreach ($config['names']['all'] as $name) {
        return given($config) + given($config['names']);
    }
    return 0;
}

/** @param array<int>|null $list */
function replaced(?array $list): int
{
    foreach ($list as &$item) {
        $list = null;
    }
    return given($list);
}

/** @param list<int>|\Traversable<int> $list */
function objects(array|\Traversable $list): int
{
    foreach ($list as $item) {
        return is_array($list) ? given($list) : iterator_count($list);
    }
    return 0;
}

final class Kept
{
    /** @var array<int>|null */
    public ?array $list = null;

    public function all(): int
    {
        foreach ($this->list as $item) {
            return given($this->list);
        }
        return 0;
    }
}

foreach ([null, 5, 'abc', ['names' => [1]]] as $config) {
    try {
        echo within($config), "\n";
    } catch (\TypeError $error) {
        echo $error->getMessage(), "\n";
    }
}
try {
    echo setting(Setting::First), "\n";
} catch (\Error $error) {
    echo $error->getMessage(), "\n";
}
