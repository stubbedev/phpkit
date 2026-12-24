<?php
namespace Failedresults;
/**
 * @template T
 * @param T $v
 * @return T
 */
function id($v) { return $v; }
final class F {}
class E { public function __toString(): string { return ''; } }
enum S { case A; }
function run(F $f, E|F $ef): void {
  id(\Nope\Cls::X);
  id((string) S::A);
  id((string) $ef);
  id(constant('Nope\X'));
  id($f());
  id(\Nope\X);
}
