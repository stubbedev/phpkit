<?php
namespace TemplateBounds;
class An {}
class Dog extends An {}
class Cat extends An {}
/**
 * @template-contravariant T
 */
interface Sink {}
/**
 * @template-covariant T
 */
interface Src {}
/**
 * @template T
 */
interface Inv {}
/**
 * @template T
 * @param callable(T): void $f
 * @param T $x
 * @return callable(T): void
 */
function wrap(callable $f, $x) { return $f; }
/**
 * @template T
 * @param callable(T): void $f
 * @param callable(T): void $g
 * @return callable(T): void
 */
function merge(callable $f, callable $g) { return $f; }
/**
 * @template T
 * @param Sink<T> $s
 * @param T $x
 * @return Sink<T>
 */
function sink($s, $x) { return $s; }
/**
 * @template T
 * @param Sink<T> $s
 * @param Sink<T> $r
 * @return Inv<T>
 */
function sinks($s, $r) { throw new \Exception; }
/**
 * @template T
 * @param Src<T> $s
 * @param T $x
 * @return Inv<T>
 */
function src($s, $x) { throw new \Exception; }
/**
 * @template T of An
 * @param Src<T> $s
 * @return T
 */
function bsrc($s) { throw new \Exception; }
/**
 * @template T of An
 * @template U of Inv<T>
 * @param U $s
 * @return T
 */
function nest($s) { throw new \Exception; }
/**
 * @template T of int|string
 * @param T $s
 * @return T
 */
function scal($s) { throw new \Exception; }
/**
 * @param Sink<An> $sa
 * @param Sink<Dog> $sd
 * @param Sink<Cat> $sc
 * @param Src<Dog> $rd
 * @param Src<string> $rs
 * @param Inv<Dog> $id
 * @param Inv<string> $is
 * @param int|float|string $ifs
 * @param Src<Dog>&Src<An> $both
 * @param array<Dog>|\Traversable<Dog> $at
 */
function run($sa, $sd, $sc, $rd, $rs, $id, $is, $ifs, $both, $at, Dog $d, Cat $c, ?Dog $nd) {
  wrap(function (An $a): void {}, $d);
  wrap(function (Dog $a): void {}, $c);
  merge(function (An $a): void {}, function (Dog $a): void {});
  merge(function (Cat $a): void {}, function (Dog $a): void {});
  merge(function (int $a): void {}, function (string $a): void {});
  sink($sa, $d);
  sink($sd, $c);
  sinks($sa, $sd);
  sinks($sc, $sd);
  src($rd, $c);
  bsrc($rd);
  bsrc($rs);
  nest($id);
  nest($is);
  scal($ifs);
  scal(1.5);
  scal(null);
  bsrc($both);
}
