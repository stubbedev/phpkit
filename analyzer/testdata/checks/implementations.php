<?php

namespace Implementations\Case1;

interface I { const A = 1; }
interface J { const A = 1; }
class C implements I, J { const A = 2; }

namespace Implementations\Case2;

interface I { const A = 1; }
interface J { const A = 1; }
interface K extends I, J {}

namespace Implementations\Case3;

interface I { const A = 1; }
class P { const A = 2; }
class C extends P implements I {}

namespace Implementations\Case4;

interface I { const A = 1; }
class P { private const A = 2; }
class C extends P implements I {}

namespace Implementations\Case5;

interface I { const A = 1; }
interface J extends I {}
class C implements I, J {}

namespace Implementations\Case6;

interface I {}
class C implements I, I {}

namespace Implementations\Case7;

interface I {}
interface J extends I, I {}

namespace Implementations\Case8;

interface I {}
interface J extends I {}
class C implements I, J {}

namespace Implementations\Case9;

interface I {}
class P implements I {}
class C extends P implements I {}

namespace Implementations\Case10;

enum E implements \UnitEnum { case A; }

namespace Implementations\Case11;

enum E: int implements \BackedEnum { case A = 1; }

namespace Implementations\Case12;

enum E implements \BackedEnum { case A; }

namespace Implementations\Case13;

enum E: int implements \UnitEnum { case A = 1; }

namespace Implementations\Case14;

interface I extends \UnitEnum {}
enum E implements I { case A; }

namespace Implementations\Case15;

interface I extends \BackedEnum {}
enum E implements I { case A; }

namespace Implementations\Case16;

class C implements \UnitEnum {}

namespace Implementations\Case17;

interface I extends \UnitEnum {}
class C implements I {}

namespace Implementations\Case18;

abstract class C implements \Traversable {}

namespace Implementations\Case19;

class C implements \Traversable {}

namespace Implementations\Case20;

enum E implements \Traversable {}

namespace Implementations\Case21;

interface I extends \Traversable {}

namespace Implementations\Case22;

abstract class C implements \Iterator, \IteratorAggregate {}

namespace Implementations\Case23;

class C extends \ArrayObject implements \Iterator { function current(): mixed {} function key(): mixed {} function next(): void {} function valid(): bool {} function rewind(): void {} }

namespace Implementations\Case24;

interface I extends \Iterator, \IteratorAggregate {}

namespace Implementations\Case25;

class C implements \DateTimeInterface {}

namespace Implementations\Case26;

class C extends \DateTime implements \DateTimeInterface {}

namespace Implementations\Case27;

class C implements \Throwable {}

namespace Implementations\Case28;

abstract class C implements \Throwable {}

namespace Implementations\Case29;

class C extends \Exception implements \Throwable {}

namespace Implementations\Case30;

class C implements \Stringable { function __toString(): string {} }

namespace Implementations\Case31;

class C implements \Stringable, \Stringable { function __toString(): string {} }

namespace Implementations\Case32;

interface I extends \Throwable {}

namespace Implementations\Case33;

enum E implements \Throwable {}

namespace Implementations\Case34;

enum E implements \DateTimeInterface {}
