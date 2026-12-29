<?php

namespace App\HandedClosures;

/** @param array{done?: callable(int): void, other?: int} $hooks */
function hooked(array $hooks): int { return count($hooks); }

/** @param array<string, callable> $hooks */
function plainHooks(array $hooks): int { return count($hooks); }

/** @param array<string, mixed> $options */
function options(array $options): int { return count($options); }

function anything(mixed $value): int { return (int) ($value === null); }

/** @param array<int, array<string, callable(int): int>> $hooks */
function nestedHooks(array $hooks): int { return count($hooks); }

/**
 * @template T
 * @param T $value
 * @return T
 */
function same(mixed $value): mixed { return $value; }

final class Handing
{
    /** @param callable(int): void $each */
    public function each(callable $each): void { $each(1); }

    /** @param mixed $service */
    public function unknownCallee($service, string $name): void
    {
        $service->each(function ($item): void { echo gettype($item); });
        $service->each(function (int $item): void { echo $item; });
        $service->$name(fn ($item): int => 1);
        $name(fn ($item): int => 1);
    }

    /** @param array<int, mixed> $list */
    public function pushed(array $list): void
    {
        array_unshift($list, static fn ($entry): int => 1);
        array_push($list, static fn ($entry): int => 1);
    }

    /** @param array<int, int> $list */
    public function builtins(array $list): void
    {
        usort($list, static fn ($a, $b): int => $a <=> $b);
        array_map(static fn ($a): int => $a, $list);
        array_walk($list, static function ($a): void { echo $a; });
        spl_autoload_register(static function ($class): void { echo $class; });
        register_shutdown_function(static function ($code): void { echo gettype($code); }, 1);
        set_error_handler(static fn ($level, $message): bool => false);
        call_user_func(static fn ($a): int => 1, 1);
    }

    public function known(self $other): void
    {
        $other->each(function ($item): void { echo $item; });
        $other->each(function ($item, $more = null): void { echo $item; });
    }

    public function items(): void
    {
        hooked(['done' => function ($item): void { echo $item; }]);
        plainHooks(['done' => function ($item): void { echo gettype($item); }]);
        options(['handler' => function ($item): void { echo gettype($item); }]);
        nestedHooks([['a' => fn ($item) => $item]]);
        anything(function ($item): void { echo gettype($item); });
        anything([function ($item): void { echo gettype($item); }]);
        same(function ($item): void { echo gettype($item); });
        new \ArrayObject(['a' => function ($item): void { echo gettype($item); }]);
    }

    public function undeclaredKeys(): void
    {
        hooked(['done' => function ($item): void { echo $item; }, 'gone' => function ($item): void { echo gettype($item); }]);
        nestedHooks([['a' => fn ($item) => $item], 'b' => fn ($item) => $item]);
    }

    /** @param mixed $service */
    public function unknownItems($service): void
    {
        $service->set(['a' => function ($item): void { echo gettype($item); }]);
    }

    public function documented(mixed $service): void
    {
        $service->each(
            /** @param int $item */
            function ($item): void { echo $item; }
        );
    }
}
