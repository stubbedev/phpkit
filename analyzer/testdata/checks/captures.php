<?php

namespace Captures\Case1;

$x = 1; $f = function () use ($x, $x) {};

namespace Captures\Case2;

$x = 1; $f = function ($x) use ($x) {};

namespace Captures\Case3;

$x = 1; $f = function () use ($x) { static $x; };

namespace Captures\Case4;

$x = 1; $f = function ($x) { static $x; };

namespace Captures\Case5;

$x = 1; $f = function () use ($x, &$x) {};

namespace Captures\Case6;

$f = function () use ($this) {};

namespace Captures\Case7;

try {} catch (\Exception $this) {}

namespace Captures\Case8;

function f() { static $this; }

namespace Captures\Case9;

function f() { global $this; }

namespace Captures\Case10;

foreach ([] as $this) {}

namespace Captures\Case11;

foreach ([] as $this => $a) {}

namespace Captures\Case12;

[$this] = [1];

namespace Captures\Case13;

$this = 1;

namespace Captures\Case14;

$this += 1;

namespace Captures\Case15;

$this++;

namespace Captures\Case16;

$a = &$this;

namespace Captures\Case17;

unset($this);

namespace Captures\Case18;

function f($this) {}

namespace Captures\Case19;

function f() { $this = 1; }

namespace Captures\Case20;

$x = 'this'; $$x = 1;

namespace Captures\Case21;

$a = &strlen('x');

namespace Captures\Case22;

$a = &array_pop($b);

namespace Captures\Case23;

$a = [&strlen('x')];

namespace Captures\Case24;

foreach (strlen('x') as &$v) {}

namespace Captures\Case25;

strlen('x') = 1;

namespace Captures\Case26;

strlen('x')[0] = 1;

namespace Captures\Case27;

array_pop($b)[0] = 1;

namespace Captures\Case28;

unset(strlen('x')[0]);
