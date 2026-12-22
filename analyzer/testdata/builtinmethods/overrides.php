<?php

namespace App\Overrides;

interface Shape
{
    public function area(int $scale): float;

    public static function unit(): int;
}

abstract class Base
{
    public function missing(int $a, int $b): void
    {
    }

    public function reference(int &$a, int $b): void
    {
    }

    public function variadic(int ...$items): void
    {
    }

    public function plain(int $item): void
    {
    }

    public function optional(int $a = 1): void
    {
    }

    public function narrowed(?int $a): void
    {
    }

    public function widened(): int
    {
        return 1;
    }

    public function &borrowed(): array
    {
        static $items = [];
        return $items;
    }

    public static function shared(): void
    {
    }

    public function own(): void
    {
    }

    protected function concealed(): void
    {
    }

    public function concrete(): void
    {
    }

    private function hidden(int $a): void
    {
    }

    public function extended(int $a): void
    {
    }
}

abstract class Child extends Base
{
    public function missing(int $a): void
    {
    }

    public function reference(int $a, int &$b): void
    {
    }

    public function variadic(int $items): void
    {
    }

    public function plain(int ...$item): void
    {
    }

    public function optional(int $a): void
    {
    }

    public function narrowed(int $a): void
    {
    }

    public function widened(): ?int
    {
        return 1;
    }

    public function borrowed(): array
    {
        return [];
    }

    public function shared(): void
    {
    }

    public static function own(): void
    {
    }

    private function concealed(): void
    {
    }

    abstract public function concrete(): void;

    private function hidden(): void
    {
    }

    public function extended(int $a, int $b): void
    {
    }
}

final class Square implements Shape
{
    public function area(float $scale): float
    {
        return $scale;
    }

    public function unit(): int
    {
        return 1;
    }
}

trait Measures
{
    abstract public function size(int $scale): int;

    public function label(): string
    {
        return 'label';
    }
}

final class Measured
{
    use Measures;

    public function size(string $scale): int
    {
        return 1;
    }

    public function label(): int
    {
        return 1;
    }
}

/** @implements \Iterator<int, int> */
final class Cursor implements \Iterator
{
    public function current()
    {
        return 1;
    }

    #[\ReturnTypeWillChange]
    public function key()
    {
        return 1;
    }

    public function next(): void
    {
    }

    public function rewind(): int
    {
        return 1;
    }

    public function valid(): bool
    {
        return false;
    }
}

final class Connection extends \PDO
{
    public function quote(string $string): string
    {
        return $string;
    }

    public function query(string $query)
    {
        return parent::query($query);
    }
}

final class Failure extends \Exception
{
    public function getMessage(): string
    {
        return 'failure';
    }

    protected function __toString(): string
    {
        return 'failure';
    }
}

final class Document extends \DOMDocument
{
    public function createElement($name, $value = 1)
    {
        return parent::createElement($name, 'text');
    }

    public function getElementsByTagName($qualifiedName)
    {
        return 1;
    }
}
