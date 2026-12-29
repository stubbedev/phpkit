<?php

namespace CapturedParameters;

/** @param array<int, string> $names */
function collects(array &$names): \Closure
{
    return function (string $name) use (&$names): void {
        if (!in_array($name, $names, true)) {
            $names[] = $name;
        }
    };
}

function needs(?float $deadline): void
{
    echo $deadline ?? 0.0;
}

function starts(?float &$deadline): \Closure
{
    return function () use (&$deadline): void {
        $deadline ??= 1.5;
        needs($deadline);
    };
}

/** @param callable(\Closure): void $run */
function late(?float &$deadline, callable $run): bool
{
    $run(function () use (&$deadline): void {
        $deadline ??= 1.5;
    });

    return $deadline !== null && microtime(true) >= $deadline - 0.05;
}

final class Each
{
    /** @param list<string> $items */
    public function __construct(private array $items)
    {
    }

    /** @param callable(string): void $run */
    public function each(callable $run): self
    {
        foreach ($this->items as $item) {
            $run($item);
        }

        return $this;
    }
}

/** @param list<string> $items */
function reused(array $items): string
{
    $names = [];
    (new Each($items))->each(function (string $item) use (&$names): void {
        $names[] = $item;
    });
    $names = implode(', ', $names);

    return $names;
}

interface Promised
{
    /**
     * @param callable(int): int $kept
     * @param callable(int): int $broken
     */
    public function then(callable $kept, callable $broken): Promised;
}

/**
 * @param array<int, int>|\ArrayAccess<int, int> $history
 *
 * @return \Closure(\Closure(int): Promised): (\Closure(int): Promised)
 */
function noted(array|\ArrayAccess &$history): \Closure
{
    return static function (\Closure $handler) use (&$history): \Closure {
        return static function (int $request) use ($handler, &$history): Promised {
            /** @var Promised $promise */
            $promise = $handler($request);

            return $promise->then(
                static function (int $value) use (&$history): int {
                    $history[] = $value;

                    return $value;
                },
                static function (int $reason) use (&$history): int {
                    $history[] = $reason;

                    return $reason;
                },
            );
        };
    };
}

/**
 * @param array<int, string|array{0: object, 1?: string}> $listeners
 *
 * @return list<\Closure(): void>
 */
function lazily(array $listeners): array
{
    $made = [];
    foreach ($listeners as &$listener) {
        if (is_array($listener) && $listener[0] instanceof \Closure) {
            $made[] = static function () use (&$listener): void {
                if ($listener[0] instanceof \Closure) {
                    $listener[0] = new \ArrayObject();
                    $listener[1] ??= '__invoke';
                }
            };
        }
    }

    return $made;
}

function reboundName(): string
{
    $x = 1;
    $read = static function () use (&$x): int {
        return $x;
    };
    $all = [$read];
    $y = 'other';
    $x = &$y;

    return $x . $all[0]();
}
