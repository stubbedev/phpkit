<?php

class ClosureSends
{
    /** @var Closure(DateTime): int */
    public Closure $one;

    /** @var array<string, Closure(DateTime): int> */
    public array $many = [];

    /** @var callable(DateTime): int */
    public static $shared;

    /** @return Closure(DateTime): int */
    public function returned() { return function ($returned) { return $returned; }; }

    /** @return Closure(DateTime): int */
    public function returnedArrow() { return fn ($arrow) => $arrow; }

    /** @return Closure(DateTime): int|Closure(int, string): int */
    public function unioned() { return function ($first, $second) { return [$first, $second]; }; }

    /** @return array<string, Closure(DateTime): int> */
    public function inArray() { return ['x' => fn ($item) => $item]; }

    /** @return Closure(DateTime): int */
    public function inTernary(bool $b) { return $b ? fn ($then) => $then : fn ($else) => $else; }

    /** @return ?callable(DateTime): int */
    public function inMatch(int $x) { return match ($x) { 1 => fn ($arm) => $arm, default => null }; }

    /** @return Closure(DateTime): int */
    public function throughVariable()
    {
        $f = fn ($held) => $held;

        return $f;
    }

    /** @return Closure(DateTime): int */
    public function declared() { return fn (int $native) => $native; }

    /** @return Closure(DateTime): int */
    public function defaulted() { return fn ($joined = 5, $alone = 3) => [$joined, $alone]; }

    /** @return Closure(DateTime): (Closure(int): string) */
    public function nested()
    {
        return function ($outer) {
            return fn ($inner) => [$outer, $inner];
        };
    }

    /** @return Closure */
    public function undescribed() { return fn ($untyped) => $untyped; }

    /** @return Generator<int, Closure(DateTime): int> */
    public function yielded() { yield fn ($yielded) => $yielded; }

    public function assigned(): void
    {
        $this->one = fn ($property) => $property;
        $this->many = ['x' => fn ($listed) => $listed];
        $this->many['x'] = fn ($offset) => $offset;
        self::$shared = fn ($static) => $static;
    }
}
