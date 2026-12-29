<?php

namespace Undeclared\CalledWithin;

abstract class Base
{
    private function pair($value) { return [1, $value]; }
    private function own($value) { return $this->through($value); }
    private function kept($value) { return $this->many() ? [$value] : $value; }
    private function any($value) { return $value; }
    protected function through($value) { return $value; }
    protected function many() { return true; }
    public function paired() { return $this->pair('a'); }
    public function owned() { return $this->own(5); }
    public function keptText() { return $this->kept('b'); }
    public function anything() { return $this->any(1); }
}
final class One extends Base { }
final class Two extends Base
{
    protected function through($value) { return [$value]; }
}

$paired = (new One)->paired();
$ownedByOne = (new One)->owned();
$ownedByTwo = (new Two)->owned();
$keptText = (new Two)->keptText();
$anything = (new One)->anything();

$arrows = (fn ($x) => (fn ($y) => [$y])($x))('a');
$three = (fn ($x) => (fn ($y) => (fn ($z) => $z)($y))($x))(1.5);
$twice = (fn ($x) => [(fn ($y) => $y)($x), (fn ($y) => $y)(1)])('a');
$held = (function ($x) { $id = fn ($y) => $y; return (fn ($z) => $id($z))($x); })(2);

$passed = call_user_func(fn ($x) => $x, 'a');
$listed = call_user_func_array(fn ($x, $y) => [$x, $y], ['a', 2]);
$named = call_user_func_array(fn ($x, $y) => [$x, $y], ['y' => 'a', 'x' => 2]);

function calls(array $list, callable $other, bool $own)
{
    $unknown = call_user_func_array(fn ($x) => [$x], $list);
    $either = call_user_func($own ? fn ($x) => [$x] : $other, 1);
    $twice = fn ($x) => [$x];
    $first = call_user_func($twice, 1);
    $second = $twice('b');
    $spread = fn ($x) => [$x];
    $some = call_user_func($spread, 1);
    $all = call_user_func_array($spread, $list);
    $written = call_user_func(function ($x) { $x = [$x]; return $x; }, 1);
    return [$unknown, $either, $first, $second, $some, $all, $written];
}

echo json_encode([$paired, $ownedByOne, $ownedByTwo, $keptText, $anything, $arrows, $three, $twice, $held, $passed, $listed, $named]), "\n";
echo json_encode(calls([null], fn ($x) => $x, false)), json_encode(calls(['x' => 1.5], fn ($x) => $x, true)), "\n";
