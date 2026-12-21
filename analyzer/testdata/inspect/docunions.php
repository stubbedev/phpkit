<?php
namespace DocUnions;

class Model {}
class Sub extends Model {}
interface Shape {}
class Square implements Shape {}

/**
 * @param Sub|Model $a
 * @param Square|Shape $b
 * @param Sub|Model|null $c
 * @param array<Sub|Model> $d
 */
function unions($a, $b, $c, $d, bool $flag): void
{
    $declared = $a;
    $implemented = $b;
    $nullable = $c;
    $nested = $d;
    $constructed = $flag ? new Model() : new Sub();
}
