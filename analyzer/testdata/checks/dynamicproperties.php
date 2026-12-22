<?php

declare(strict_types=1);

namespace Checks\DynamicProperties;

final class ListedNames
{
    private int $first = 1;
    private int $second = 2;
    private int $other = 3;

    public function set(int $value): void
    {
        foreach (['first', 'second'] as $name) {
            $this->$name = $value;
        }
    }
}

final class DocumentedNames
{
    private int $first = 1;
    private int $second = 2;
    private int $other = 3;

    /** @param 'first'|'second' $name */
    public function get(string $name): int
    {
        return $this->$name;
    }
}

final class AnyName
{
    private int $first = 1;

    public function get(string $name): int
    {
        return $this->$name;
    }
}

final class PrefixedName
{
    private int $first = 1;

    public function get(int $number): int
    {
        return $this->{'item' . $number};
    }
}

final class NumericName
{
    private int $first = 1;

    public function get(int $name): int
    {
        return $this->{$name};
    }
}

final class StaticNames
{
    private static int $first = 1;
    private static int $second = 2;

    public static function get(): int
    {
        $name = 'first';

        return self::$$name;
    }
}

final class ReadOnlyNames
{
    private int $first;

    public function get(): int
    {
        $name = 'first';

        return $this->$name;
    }
}

final class AppendedNames
{
    /** @var list<int> */
    private array $first = [];

    public function append(): void
    {
        $name = 'first';
        $this->{$name}[] = 1;
    }
}

final class NarrowedNames
{
    private int $first = 1;
    private int $second = 2;

    public function get(string $name): int
    {
        $read = function () use ($name): int {
            return $name === 'first' ? $this->$name : 0;
        };

        return $read();
    }
}

trait ReadsAnyName
{
    public function get(string $name): int
    {
        return $this->$name;
    }
}

final class TraitName
{
    use ReadsAnyName;

    private int $first = 1;
}
