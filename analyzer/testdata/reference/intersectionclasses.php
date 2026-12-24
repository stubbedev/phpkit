<?php
namespace Intersectionclasses;
interface Timed { const T = 1; public static function make(): int; }
interface Other { public static function own(int $i): string; }
class Uid {
    final public const int N = 2;
    public static int $n = 1;
    public string $s;
    final public function __construct(string $s) { $this->s = $s; }
    public static function own(int $i): string { return (string) $i; }
    public function inst(): int { return 1; }
}
class Plain {}
class F {
    /** @param class-string<Uid&Timed> $class
     * @param class-string<Other&Timed> $faces
     * @param class-string<Timed> $face
     * @param class-string<(Uid&Timed)|Plain> $union */
    public function classes(string $class, string $faces, string $face, string $union): void {
        echo (new $class())->s, (new $class(1))->s, (new $class('a'))->s;
        echo $class::make(), $class::own(1), $class::own('a'), $class::own(), $class::$n, $class::N;
        echo gettype($class::nope()), gettype($class::$nope), gettype($class::NOPE);
        echo $faces::own('a'), $faces::make(), gettype($faces::nope());
        echo gettype(new $faces()), gettype(new $face(1));
        echo $union::make(), gettype($union::nope());
        $class::inst();
        echo $class::MAKE();
    }
    public function objects(Uid&Timed $object): void {
        echo $object::make(), $object::own('a'), $object::$n, $object::N;
        echo gettype($object::nope()), gettype($object::$nope), gettype($object::NOPE);
    }
}
