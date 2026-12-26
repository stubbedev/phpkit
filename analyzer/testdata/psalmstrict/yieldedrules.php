<?php

namespace YieldedKeys;

class Rules
{
    /** @return iterable<string> */
    public static function plain(): iterable
    {
        yield 'a';
        yield 'b';
    }

    /** @return iterable<string> */
    public static function objects(): iterable
    {
        yield new \stdClass() => 'a';
    }

    /** @return iterable<string> */
    public static function stringKeys(string $k): iterable
    {
        yield $k => 'a';
        yield from ['x' => 'b'];
    }

    /** @return \Generator<string> */
    public static function generator(): \Generator
    {
        yield 1;
    }

    /** @return iterable<string> */
    public static function first(int $depth): iterable
    {
        yield 'a';
        if ($depth > 0) {
            yield from self::second($depth - 1);
        }
    }

    /** @return iterable<string> */
    public static function second(int $depth): iterable
    {
        yield from self::first($depth);
    }

    /** @return iterable<string> */
    public static function badSecond(int $depth): iterable
    {
        yield from self::plain();
        yield from self::badFirst($depth);
    }

    /** @return iterable<string> */
    public static function badFirst(int $depth): iterable
    {
        yield 1.5 => 'a';
        yield from self::badSecond($depth);
    }

    /** @return iterable<string> */
    public function own(): iterable
    {
        yield 'a';
    }

    /** @return iterable<string> */
    private function hidden(): iterable
    {
        yield 'a';
    }

    /** @return iterable<string> */
    final public function fixed(): iterable
    {
        foreach (self::plain() as $k => $v) {
            yield $k => $v;
        }
    }

    public function calls(): array
    {
        return [
            [...self::plain()],
            [...static::plain()],
            [...$this->own()],
            [...$this->hidden()],
            [...$this->fixed()],
        ];
    }

    /** @return iterable<string> */
    public static function lambda(): iterable
    {
        $f = fn () => yield from self::objects();
        yield 'a';
        foreach ($f() as $v) {
            yield $v;
        }
    }
}
