<?php
namespace MissingConstantTypes;
class A {
  /** @var array */
  const A = [1];
  /** @var iterable */
  const B = [1];
  const array C = [1];
  const D = [1];
  /** @var array<string, array> */
  const E = ['a' => []];
  /** @var \Traversable */
  const F = 1;
  /** @var \ArrayObject|null */
  const I = null;
  /** @var array<int> */
  const array J = [1];
}
enum E { /** @var array */ const A = [1]; }
interface I { /** @var array */ const A = [1]; }
trait T { /** @var array */ const A = [1]; }
class U { use T; }
$x = new class { /** @var array */ const A = [1]; };
