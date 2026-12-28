<?php

namespace Issues\InheritedClasses;

interface Base {
    /** @param Missing $m
     * @return Gone */
    public function run($m);
    /** @param list<Missing> $m
     * @return list<Gone> */
    public function native(array $m): array;
}
abstract class Child implements Base {
    public function run($m) { return $m; }
    public function native(array $m): array { return $m; }
}
final class Grand extends Child {
    public function native(array $m): array { return []; }
}
final class Own implements Base {
    /** @param int $m
     * @return int */
    public function run($m) { return $m; }
    /** {@inheritdoc} */
    public function native(array $m): array { return $m; }
}
/** @template T */
interface Fac {
    /** @param class-string<T> $c */
    public function with(string $c): void;
}
/** @template T of Lost
 * @implements Fac<T> */
final class LostFac implements Fac { public function with(string $c): void {} }
/** @implements Fac<Lost> */
final class LostFac2 implements Fac { public function with(string $c): void {} }
/** @template T of Lost */
final class LostHolder { /** @param T $c
 * @return T */ public function with($c) { return $c; }
 /** @var T */ public $p;
}
/** @template T of Lost
 * @param T $c
 * @return list<T> */
function f($c) { return [$c]; }

final class Known
{
}

/** @implements Fac<Known> */
final class KnownFac implements Fac
{
    public function with(string $c): void
    {
    }
}
