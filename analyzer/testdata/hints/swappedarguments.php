<?php

namespace SwappedArguments;

function tree(array $nodes, int $level = 2, int $size = 1, int $index = 1): void
{
    foreach ($nodes as $node) {
        tree($node, $level, $index, $size);
        tree($node, $level, $size, $index);
    }
}

function branch(array $nodes, int $level = 2, int $size = 1, int $index = 1): void
{
    foreach ($nodes as $node) {
        branch($node, $level, $index, $size);
        branch($node, $level + 1, $index, $size);
        branch($node, $index, $size, $level);
    }
}

final class Box
{
    public static int $columnCount = 0;

    public function __construct(public readonly int $width, public readonly int $height, private int $rowCount = 0)
    {
    }

    public function getHeight(): int
    {
        return $this->height;
    }

    public function getWidth(): int
    {
        return $this->width;
    }

    public function get(): int
    {
        return $this->rowCount;
    }

    public function resized(int $height, int $width): self
    {
        return new self($height, $width);
    }

    public function kept(int $height, int $width): self
    {
        return new self($width, $height);
    }

    public function sameAs(Box $other): bool
    {
        return fits($other->getHeight(), $other->getWidth());
    }

    public function within(Box $other): bool
    {
        return fits($other?->height, $this->width);
    }

    public function resizing(int $width, int $height): self
    {
        return $width > $height ? $this : new self($width, $height);
    }

    public function cells(): int
    {
        return cells(self::$columnCount, $this->rowCount);
    }

    public function named(int $height, int $width): self
    {
        return new self(width: $height, height: $width);
    }

    public function dynamic(string $height, string $width): self
    {
        return new self($this->{$height}, $this->{$width});
    }

    public function transposed(int $height, int $width): self
    {
        return new self($height, $width);
    }

    public function quarterTurn(int $height, int $width, bool $turn): self
    {
        return $turn ? new Box($height, $width) : new self($width, $height);
    }

    public function computed(int $height, int $width): self
    {
        return new self($height * 2, $width);
    }
}

function fits(int $width, int $height): bool
{
    return $width < 100 && $height < 100;
}

function cells(int $row_count, int $column_count): int
{
    return $row_count * $column_count;
}

function replaced(string $search, string $replace, string $subject): string
{
    return str_replace($replace, $search, $subject);
}

function roundTrip(string $search, string $replace, string $subject): bool
{
    return str_replace($replace, $search, str_replace($search, $replace, $subject)) === $subject;
}

function reverseReplaced(string $search, string $replace, string $subject): string
{
    return str_replace($replace, $search, $subject);
}

function swapPair(int $first, int $second): array
{
    return [$second, $first];
}

function pair(int $first, int $second): array
{
    return swapPair($second, $first);
}

function less(int $a, int $b): bool
{
    return $a < $b;
}

function more(int $a, int $b): bool
{
    return less($b, $a);
}

function listed(string ...$names): int
{
    return count($names);
}

function listing(string $names, string $other): int
{
    return listed($other, $names) + listed(...[$other, $names]);
}

function closures(): array
{
    return [
        static fn(int $height, int $width): bool => fits($height, $width),
        static function (int $height, int $width): bool {
            return fits($width, $height);
        },
    ];
}

function either(Box|Crate $thing, int $height, int $width): object
{
    return $thing->resizing($height, $width);
}

final class Crate
{
    public function resizing(int $width, int $height): self
    {
        return $width > $height ? $this : new self();
    }
}

function rounds(int $height, int $width): int
{
    $total = 0;
    while (fits($height, $width)) {
        $total += $width;
        $width++;
    }

    return $total;
}

$height = random_int(1, 5);
$width = random_int(1, 5);
fits($height, $width);
