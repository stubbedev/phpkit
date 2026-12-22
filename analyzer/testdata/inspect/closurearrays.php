<?php

/** @param array<Closure(string): int> $closures */
function takesStrings(array $closures): void
{
}

class ClosureArrays
{
    /** @var array<Closure(DateTime): int> */
    public array $stored = [];

    /** @return array<string, Closure(DateTime): int> */
    public function returned(): array
    {
        $held = ['a' => fn ($a) => $a, 'b' => function ($b) { return $b; }];

        return $held;
    }

    /** @return array<string, Closure(DateTime): int> */
    public function written(): array
    {
        $held = [];
        $held['a'] = fn ($a) => $a;
        $held['b'] = 5;

        return $held;
    }

    /** @return array<string, array<Closure(DateTime): int>> */
    public function nested(): array
    {
        $held = ['a' => ['b' => fn ($a) => $a]];
        $held['c'][] = fn ($b) => $b;

        return $held;
    }

    /** @return array<Closure(DateTime): int> */
    public function sentTwice(): array
    {
        $held = ['a' => fn ($both) => $both];
        takesStrings($held);
        $held['b'] = fn ($late) => $late;

        return $held;
    }

    public function assigned(): void
    {
        $held = ['a' => fn ($a) => $a];
        $this->stored = $held;
    }

    /** @return iterable<array<Closure(DateTime): int>> */
    public function yielded(): iterable
    {
        $held = ['a' => fn ($a) => $a];
        yield $held;
    }

    /** @return array<Closure(DateTime): int> */
    public function itemOfLiteral(): array
    {
        $held = fn ($a) => $a;

        return ['a' => $held];
    }

    /** @return array<Closure(DateTime): int> */
    public function probed(): array
    {
        $held = ['a' => fn ($a) => $a];
        if (isset($held['a'])) {
            echo 1;
        }

        return $held;
    }

    /** @return array<Closure(DateTime): int> */
    public function branched(bool $b): array
    {
        $held = ['a' => $b ? fn ($then) => $then : fn ($else) => $else];

        return $held;
    }

    /** @return Closure(DateTime): int */
    public function absorbed(callable $callable, bool $b): Closure
    {
        $held = $b ? $callable : fn ($a) => $a;

        return $held;
    }

    /** @return array<Closure(DateTime): int>|null */
    public function nullable(): ?array
    {
        $held = ['a' => fn ($a) => $a];

        return $held;
    }

    /** @return array<Closure(DateTime): int>|null */
    public function nullableLiteral(): ?array
    {
        return ['a' => fn ($a) => $a];
    }

    public function escaped(): array
    {
        $held = ['a' => fn ($a) => $a];
        takesStrings($held);

        return $held;
    }

    /** @return array<Closure(DateTime): int> */
    public function captured(): array
    {
        $held = ['a' => fn ($a) => $a];
        $other = function () use ($held) {
            return $held;
        };
        $other();

        return $held;
    }

    /** @return array<Closure(DateTime): int> */
    public function sentWhereAssigned(): array
    {
        takesStrings($held = ['a' => fn ($a) => $a]);

        return $held;
    }
}
