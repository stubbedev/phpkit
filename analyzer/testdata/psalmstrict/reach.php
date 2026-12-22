<?php

namespace Reach;

final class Flags
{
    /** @var int-mask<1, 2, 4> */
    public static int $default = 0;

    /** @var int-mask<1, 2, 4> */
    private int $used = 0;

    /** @param int-mask<1, 2, 4>|null $flags */
    public function changed(?int $flags = null): bool
    {
        $flags ??= self::$default;

        return $this->used !== $flags;
    }

    public function used(): int
    {
        return $this->used;
    }

    public function set(int $flags): bool
    {
        return $this->used === $flags;
    }
}

final class Exits
{
    public ?int $exit = null;

    public ?int $other = null;

    public int $first = 0;

    public int $second = 0;

    /** @param array<string, mixed> $info */
    public function fromMixed(array $info): int
    {
        $this->exit = $info['exitcode'];

        return $this->exit;
    }

    public function fromOther(): int
    {
        $this->exit = $this->other;

        return $this->exit;
    }

    /** @return int<0, max> */
    public function difference(): int
    {
        return $this->first - $this->second;
    }

    /** @return int<0, 100> */
    public function share(): int
    {
        return $this->first > 0 ? (int) round((float) $this->second / 2.0) : 0;
    }
}

final class Counted implements \Countable
{
    public int $first = 0;

    #[\Override]
    public function count(): int
    {
        return $this->first;
    }
}

final class Converted
{
    public string $text = '';

    public function arguments(string|\Stringable|false $falsy, \Stringable|int $number, \Stringable $plain): string
    {
        return trim($falsy) . trim($number) . trim($plain) . 'a' . $plain;
    }

    /** @param \Stringable|list<int> $list */
    public function property(\Stringable|array $list): void
    {
        $this->text = $list;
    }

    public function falsy(string|\Stringable|false $given): string
    {
        return $given;
    }

    public function number(string|\Stringable|int $given): string
    {
        return $given;
    }
}

abstract class Started
{
    private int $hidden;

    protected int $shown;

    public function __construct()
    {
        $this->start();
        $this->own();
    }

    public function start(): void
    {
        $this->shown = 1;
    }

    private function own(): void
    {
        $this->hidden = 1;
    }

    public function sum(): int
    {
        return $this->hidden + $this->shown;
    }
}

abstract class Opened
{
    protected int $shown;

    public function __construct()
    {
        $this->start();
    }

    public function start(): void
    {
        $this->shown = 1;
    }
}

final class Inherits extends Started
{
}

final class Casts
{
    /** @param resource|string|\Iterator<int, int> $input */
    public function text($input): string
    {
        if (\is_resource($input) || $input instanceof \Iterator) {
            return '';
        }

        return (string) $input;
    }

    public function directory(): string
    {
        return getcwd() ?: '';
    }

    public function invoked(): int
    {
        return (static fn () => 1)();
    }

    public function assigned(): int
    {
        $one = static fn () => 1;

        return $one();
    }
}
