<?php

namespace App\Proof;

final class Counter
{
    public int $count = 0;

    public readonly int $limit;

    /**
     * @param list<int> $limits
     */
    public function __construct(array $limits)
    {
        foreach ($limits as $limit) {
            $this->limit = $limit;
        }
    }

    public function add(int $by): void
    {
        $this->count = $by;
    }
}

final class Label
{
    public function add(string $text): void
    {
        echo $text;
    }
}

/**
 * @param callable(int): int $signed
 */
function takesSigned(callable $signed): int
{
    return $signed(1);
}

function calls(Counter|Label $either, callable $plain, \Closure $closure, int $n): void
{
    $either->add($n);
    $plain($n);
    $closure($n);
    takesSigned($plain);
    takesSigned(fn (int $i): int => $i);
}

function names(Counter $counter, string $name): void
{
    $counter->$name();
    echo $counter->$name;
    echo $$name;

    $known = 'count';
    echo $counter->$known;
}

function casts(float $wide): int
{
    return (int) $wide;
}

function raises(int|string $base): void
{
    var_dump($base ** 2);
}

final class Secret
{
    private function hidden(): void
    {
    }

    protected function __clone()
    {
    }
}

function outside(callable $plain): void
{
    $plain();
}

function hides(Secret $secret): void
{
    outside([$secret, 'hidden']);
    $copy = clone $secret;
}
