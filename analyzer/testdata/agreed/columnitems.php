<?php
namespace Agreed\Columnitems;
class St { static function uc(string $s): string { return $s; }
/** @param mixed $m */
function a(string $s, $m): void {
 $w = preg_split('/\s+/u', $s, -1, PREG_SPLIT_NO_EMPTY); \Agreed\shown($w);
 $x = array_map(static::uc(...), $w);
 $x = array_map(self::uc(...), $w); $x = array_map(St::uc(...), $w);
 $x = array_map(fn (string $x) => $x, $w); $x = array_map('trim', $w);
 $x = implode(',', array_map(St::uc(...), preg_split('/\r?\n/', $s)));
}
function h(\ReflectionUnionType $u, \ReflectionIntersectionType $i, \ReflectionClass $c): void {
 \Agreed\shown($u->getTypes());
 $x = array_map(static fn (\ReflectionType $x) => 1, $u->getTypes());
 $x = array_map(static fn (\ReflectionType $x) => 1, $i->getTypes());
 $x = array_map(static fn (\ReflectionMethod $x) => 1, $c->getMethods());
}
}
