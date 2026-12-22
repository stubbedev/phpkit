<?php

/** @template T */
interface AncestorBox {}
/** @template T
 * @extends AncestorBox<T> */
interface AncestorWrap extends AncestorBox {}
/** @template T
 * @extends AncestorBox<T> */
interface AncestorWrap2 extends AncestorBox {}
/** @implements AncestorWrap<int>
 * @implements AncestorWrap2<string> */
class AncestorA implements AncestorWrap, AncestorWrap2 {}
/** @extends AncestorWrap<int>
 * @extends AncestorWrap2<string> */
interface AncestorB extends AncestorWrap, AncestorWrap2 {}
/** @implements AncestorWrap<int>
 * @implements AncestorBox<string> */
class AncestorC implements AncestorWrap, AncestorBox {}
/** @implements AncestorBox<int> */
class AncestorD implements AncestorBox {}
/** @implements AncestorBox<string> */
class AncestorE extends AncestorD implements AncestorBox {}
/** @template T
 * @implements AncestorBox<T> */
class AncestorF implements AncestorBox {}
/** @extends AncestorF<int>
 * @implements AncestorBox<string> */
class AncestorG extends AncestorF implements AncestorBox {}
/** @extends AncestorF<int>
 * @implements AncestorWrap<string> */
class AncestorH extends AncestorF implements AncestorWrap {}
/** @extends AncestorF<int>
 * @implements AncestorWrap<int> */
class AncestorI extends AncestorF implements AncestorWrap {}
/** @template ArrayObject */
class SameName {}
/** @template AncestorBox */
class SameName2 {}
/** @template ArrayObject
 * @param ArrayObject $a */
function same($a): void { var_dump($a); }
/** @implements IteratorAggregate<int, string>
 * @implements Iterator<int, int> */
abstract class AncestorK implements IteratorAggregate, AncestorWrap {}
/** @extends ArrayObject<int, string>
 * @implements IteratorAggregate<int, int> */
class AncestorL extends ArrayObject implements IteratorAggregate {}
/** @template T of array{a: int} = array{a: string} */
class D1 {}
/** @template T of int = mixed */
class D2 {}
/** @template T of int = int|string */
class D3 {}
/** @template T of string = null */
class D4 {}
/** @template T of float = int */
class D5 {}
/** @template T of object = \Countable */
class D6 {}
/** @template T of \Countable = \Iterator */
class D7 {}
/** @template T of array = string
 * @template U of string = T
 * @template V of int = U */
class D8 {}
/** @template T of X
 * @template X of AncestorBox<T> */
class CB {}
/** @template T of AncestorBox<T> */
class CB2 {}
/** @template T of X
 * @template X of X */
class CB3 {}
/** @template T of X|int
 * @template X of array<T> */
class CB4 {}
/** @template T of X|int
 * @template X of T|string */
class CB5 {}
/** @template T = array<T> */
class CD {}
