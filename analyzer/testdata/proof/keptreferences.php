<?php

declare(strict_types=1);

namespace KeptReferences;

final class Untyped
{
    /** @var mixed */
    private $held;

    /** @param array<int> $values */
    public function keep(array &$values): void
    {
        $this->held = &$values;
    }

    public function spoil(): void
    {
        $this->held = 'x';
    }

    public function reads(): bool
    {
        return $this->held === null;
    }
}

final class Typed
{
    private array $held = [];

    /** @param array<int> $values */
    public function keep(array &$values): void
    {
        $this->held = &$values;
    }

    public function spoil(): void
    {
        $this->held = ['x'];
    }

    public function reset(): void
    {
        $this->held = [];
    }
}

final class Promoted
{
    public function __construct(private int &$count)
    {
    }

    public function step(): void
    {
        $this->count++;
    }
}

final class Nested
{
    /** @var array<mixed> */
    public array $all = [];

    public static mixed $last = null;

    public function append(int &$value): void
    {
        $this->all[] = &$value;
    }

    public function through(int &$value): void
    {
        $local = &$value;
        self::$last = &$local;
    }

    public function within(int &$value): void
    {
        $this->all = ['x' => [&$value]];
    }

    /** @return \Closure(): void */
    public function closure(int &$value): \Closure
    {
        return function () use (&$value): void {
            $value = 'x';
        };
    }

    /** @param array<int> $values */
    public function items(array &$values): void
    {
        foreach ($values as &$value) {
            $this->all[] = &$value;
        }
    }

    public function spoil(): void
    {
        $this->all[0] = 'x';
        $this->all['x'][0] = 'x';
        self::$last = 'x';
    }
}

final class LetsGo
{
    /** @param array<mixed> $tree */
    public function walk(array &$tree, string $key): void
    {
        $node = &$tree;
        $node = &$node[$key];
        $node = 1;
    }

    /** @param array<int> $values */
    public function sums(array $values, int &$sum): void
    {
        array_walk($values, function (int $value) use (&$sum): void {
            $sum += $value;
        });
    }

    /** @param array<int> $values */
    public function copies(array &$values): int
    {
        $copy = [&$values];

        return count($copy);
    }

    /** @param array<int> $values */
    public function collects(array &$values): \Closure
    {
        return function (int $value) use (&$values): void {
            $values[] = $value;
        };
    }

    /** @param array<mixed> $tree */
    public function sets(array &$tree, string $key): void
    {
        $tree = &$tree[$key];
        $tree = 'x';
    }

    public function spoil(): void
    {
        echo 'x';
    }
}

function untyped(): int
{
    $a = [1];
    $keeps = new Untyped();
    $keeps->keep($a);
    $keeps->spoil();

    return count($a);
}

function untypedAssignedAgain(): int
{
    $a = [1];
    $keeps = new Untyped();
    $keeps->keep($a);
    $a = [2];
    $keeps->spoil();

    return count($a);
}

function untypedOnOnePath(bool $keep): int
{
    $a = [1];
    $keeps = new Untyped();
    if ($keep) {
        $keeps->keep($a);
    }
    $keeps->spoil();

    return count($a);
}

function appended(): int
{
    $a = 1;
    $nested = new Nested();
    $nested->append($a);
    $nested->spoil();

    return $a;
}

function through(): int
{
    $a = 1;
    $nested = new Nested();
    $nested->through($a);
    $nested->spoil();

    return $a;
}

function within(): int
{
    $a = 1;
    $nested = new Nested();
    $nested->within($a);
    $nested->spoil();

    return $a;
}

function closure(): int
{
    $a = 1;
    $spoil = (new Nested())->closure($a);
    $spoil();

    return $a;
}

function typedItems(): int
{
    $a = [1];
    $keeps = new Typed();
    $keeps->keep($a);
    $keeps->spoil();
    foreach ($a as $value) {
        return $value;
    }

    return 0;
}

function keptAsMixed(mixed $a): int
{
    if (!is_array($a)) {
        return 0;
    }
    $keeps = new Typed();
    $keeps->keep($a);
    $a = json_decode(PHP_VERSION);
    $keeps->reset();

    return count($a);
}

function maybeDefined(bool $keep): int
{
    $keeps = new Untyped();
    if ($keep) {
        $a = [1];
        $keeps->keep($a);
    }
    $keeps->spoil();

    return $a === null ? 0 : 1;
}

// silent from here
function typed(): int
{
    $a = [1];
    $keeps = new Typed();
    $keeps->keep($a);
    $keeps->spoil();

    return count($a);
}

function promoted(): int
{
    $a = 1;
    $keeps = new Promoted($a);
    $keeps->step();

    return $a;
}

function beforeAnythingRuns(): int
{
    $a = [1];
    $keeps = new Untyped();
    $keeps->keep($a);

    return count($a);
}

function nothingWritten(): int
{
    $a = [1];
    $keeps = new Untyped();
    $keeps->keep($a);
    echo $keeps->reads() ? 'a' : 'b';

    return count($a);
}

function untied(): int
{
    $a = [1];
    $keeps = new Untyped();
    $keeps->keep($a);
    unset($a);
    $a = [2];
    $keeps->spoil();

    return count($a);
}

function tiedToAnother(): int
{
    $a = [1];
    $b = [2];
    $keeps = new Untyped();
    $keeps->keep($a);
    $a = &$b;
    $keeps->spoil();

    return count($a);
}

function another(): int
{
    $a = [1];
    $b = [2];
    $keeps = new Untyped();
    $keeps->keep($a);
    $keeps->spoil();

    return count($b);
}

function letGo(): int
{
    $tree = ['a' => 1];
    $values = [1];
    $sum = 0;
    $lets = new LetsGo();
    $lets->walk($tree, 'a');
    $lets->sums([1, 2], $sum);
    echo $lets->copies($values);
    $lets->sets($tree, 'b');
    $collect = $lets->collects($values);
    $collect(3);
    $lets->spoil();

    return count($tree) + count($values) + abs($sum);
}
