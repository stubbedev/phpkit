<?php

namespace Inspect\Docs;

interface Flags
{
    public const A = 1;
    public const B = 2;
    public const C_ONE = 'x';
}

enum Suit: string
{
    case Hearts = 'h';
    case Spades = 's';
}

/**
 * @phpstan-type Pair array{a: int, b?: string}
 */
final class Types
{
    /**
     * @param key-of<array{a: int, b: string}> $key
     * @param value-of<array{a: int, b: string}> $value
     * @param int-mask<1, 2, 4> $mask
     * @param Flags::A|Flags::B $constants
     * @param Flags::C_* $wildcard
     * @param value-of<Suit> $backing
     * @param Pair $pair
     * @param new<\ArrayObject<int, string>> $made
     */
    public function params($key, $value, $mask, $constants, $wildcard, $backing, $pair, $made): void
    {
        $all = [$key, $value, $mask, $constants, $wildcard, $backing, $pair, $made];
    }
}

interface Resolver
{
    /**
     * @template TClass of object
     * @param string|class-string<TClass> $abstract
     * @return ($abstract is class-string<TClass> ? TClass : mixed)
     */
    public function make(string $abstract): mixed;
}

function resolved(Resolver $resolver): void
{
    $flags = $resolver->make(Flags::class);
    $named = $resolver->make('flags');
}

interface Leveled
{
    public const LOW = 1;
    public const HIGH = 2;

    /** @return self::LOW|self::HIGH */
    public function level(): int;
}

abstract class Leveling implements Leveled
{
    public function level(): int
    {
        return self::LOW;
    }
}

final class Concrete extends Leveling
{
}

function leveled(Concrete $concrete): void
{
    $level = $concrete->level();
}

class Hidden
{
    /** @var list<string> */
    private array $names = [];

    /** @return list<string> */
    private function names(): array
    {
        return $this->names;
    }
}

final class Revealing extends Hidden
{
    private array $names = [];

    private function names(): array
    {
        return $this->names;
    }

    public function shown(): void
    {
        $names = $this->names;
        $listed = $this->names();
    }
}
