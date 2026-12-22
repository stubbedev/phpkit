<?php
namespace Methodexistence;
final class Done { function sd(): void {} }
final class Magic { function __call(string $n, array $a): mixed { return 1; } }
/** @method void docced() */
final class Doc { }
/** @mixin Done */
final class Mix { }
class App { function f(): void {} private function p(): void {} }
class Sub extends App {}
enum E { case A; public static function z(): void {} }
trait T { function x(): void { if (method_exists($this, 'nope')) { echo 1; } if (method_exists($this, 'x')) { echo 1; } } }
class UT { use T; function u(): void { if (method_exists($this, 'u')) { echo 1; } if (method_exists($this, 'v')) { echo 1; } if (method_exists(static::class, 'u')) { echo 1; } if (method_exists(self::class, 'u')) { echo 1; } } }
final class UF { use T; function u(): void { if (method_exists($this, 'v')) { echo 1; } if (method_exists(self::class, 'v')) { echo 1; }} }
/** @param class-string<App> $cs @param class-string<Done> $cd */
function h(Done $d, Magic $g, Doc $o, Mix $x, App $a, E $e, string $m, Done|App $u, ?Done $q, string $cs, string $cd, Sub $s, object $ob): void {
  if (method_exists($d, 'nope')) { echo 1; }
  if (method_exists($d, 'sd')) { echo 1; }
  if (method_exists($d, 'SD')) { echo 1; }
  if (method_exists($g, 'nope')) { echo 1; }
  if (method_exists($o, 'nope')) { echo 1; }
  if (method_exists($o, 'docced')) { echo 1; }
  if (method_exists($x, 'nope')) { echo 1; }
  if (method_exists($x, 'sd')) { echo 1; }
  if (method_exists($a, 'nope')) { echo 1; }
  if (method_exists($a, 'f')) { echo 1; }
  if (method_exists($a, 'p')) { echo 1; }
  if (method_exists('Methodexistence\Done', 'nope')) { echo 1; }
  if (method_exists(Done::class, 'sd')) { echo 1; }
  if (method_exists(App::class, 'nope')) { echo 1; }
  if (method_exists(App::class, 'f')) { echo 1; }
  if (method_exists('Nowhere', 'f')) { echo 1; }
  if (method_exists($d, $m)) { echo 1; }
  if (method_exists($e, 'nope')) { echo 1; }
  if (method_exists($e, 'cases')) { echo 1; }
  if (method_exists($e, 'z')) { echo 1; }
  if (method_exists($u, 'nope')) { echo 1; }
  if (method_exists($u, 'sd')) { echo 1; }
  if (method_exists($q, 'nope')) { echo 1; }
  if (method_exists($q, 'sd')) { echo 1; }
  if (method_exists($s, 'f')) { echo 1; }
  if (method_exists($ob, 'f')) { echo 1; }
  if (!method_exists($d, 'nope')) { echo 1; }
  $r = method_exists($d, 'nope');
}
