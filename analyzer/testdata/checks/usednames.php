<?php

namespace UsedNames\Case1;

function f() {} function f() {}

namespace UsedNames\Case2;

function f() {} function F() {}

namespace UsedNames\Case3;

function f() {} if (rand()) { function f() {} }

namespace UsedNames\Case4;

if (rand()) { function f() {} } else { function f() {} }

namespace UsedNames\Case5;

use function A\f; function f() {}

namespace UsedNames\Case6;

use function A\F; function f() {}

namespace UsedNames\Case7;

function f() {} use function A\f;

namespace UsedNames\Case8;

use function A\f; use function B\f;

namespace UsedNames\Case9;

use function A\f; use function B\F;

namespace UsedNames\Case10;

use function A\f; use function A\f;

namespace UsedNames\Case11;

use function A\f, B\f;

namespace UsedNames\Case12;

use const A\X; const X = 1;

namespace UsedNames\Case13;

use const A\X; const x = 1;

namespace UsedNames\Case14;

const X = 1; use const A\X;

namespace UsedNames\Case15;

use const A\X; use const B\X;

namespace UsedNames\Case16;

use const A\X; use const B\x;

namespace UsedNames\Case17;

use const N\X; const X = 1;

namespace UsedNames\Case18;

use function N\f; function f() {}

namespace UsedNames\Case19;

use A\{function f, const f, f}; function g() {}

namespace UsedNames\Case20;

use A\{function f, function g as f};

namespace UsedNames\Case21;

const X = 1; const X = 2;

namespace UsedNames\Case22;

class strlen {} function strlen() {}

namespace UsedNames\Case23;

class A {}
class A {}

namespace UsedNames\Case24;

class A {}
class a {}

namespace UsedNames\Case25;

class A {}
interface A {}

namespace UsedNames\Case26;

if (rand()) { class A {} } else { class A {} }

namespace UsedNames\Case27;

class A {} if (rand()) { class A {} }

namespace UsedNames\Case28;

use A\B; class B {}

namespace UsedNames\Case29;

use A\B; use C\B;

namespace UsedNames\Case30;

use A\B; use C\b;

namespace UsedNames\Case31;

use N\B; class B {}

namespace UsedNames\Case32;

class B {} use A\B;

namespace UsedNames\Case33;

function g() { class Q {} }
class Q {}

namespace UsedNames\Case34;

use function strlen; function strlen() {}

namespace UsedNames\Case35;

use function A\f; if (rand()) { function f() {} }

namespace UsedNames\Case36;

use A\B; if (rand()) { class B {} }

namespace UsedNames\Case37;

use const A\X; if (rand()) { define('X', 1); }

namespace UsedNames\Case38;

use A\B, A\B;

namespace UsedNames\Case39;

use A\B; use A\B;

namespace UsedNames\Case40;

use A\{B, C}; use D\C;

namespace UsedNames\Case41;

use N\B; use A\B;

namespace UsedNames\Case42;

use N\B; class B {}
class B {}

namespace UsedNames\Case43;

use \N\B; class B {}

namespace UsedNames\Case44;

use Q\B; class C {}

namespace UsedNames\Case45;

class One {}
use Q\One;

namespace UsedNames\Case46;

use Q\one;

namespace UsedNames\Case47;

class B { public $p { #[\Override] get => 1; } }
