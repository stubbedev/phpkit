<?php
namespace Introspection;
use function PHPStan\dumpType;
class R { const MAGIC = ['__toString' => 'string', '__x' => 'int']; const IDE = ['a' => 'x', 'b' => 'y']; }
class C {
  private static array $rt = [];
  private static $res;
  private array $h = [];
  /** @var array<int, string> */ public array $levels = [];
  private static array $m = [];
  private array|false $fmt;
  private array $patch = ['force' => null, 'deprecations' => true];
  /** @return string[] */
  function own(string $class, ?string $parent): array {
    $own = class_implements($class, false);
    dumpType($own);
    foreach ($own as $i) { foreach (class_implements($i) as $x) { unset($own[$x]); } }
    dumpType($own);
    return $own;
  }
  function a(string $class, $parent): void {
    dumpType(spl_autoload_functions());
    if (!\is_array($f = spl_autoload_functions())) { return; }
    $own = $this->own($class, $parent ?: null);
    $all = $parent ? class_implements($parent, false) : [];
    dumpType($own); dumpType($all); dumpType(class_uses($class, false)); dumpType($own + class_uses($class, false));
    foreach ($own + class_uses($class, false) as $use) {
      dumpType($use);
      if (class_exists($use, false)) { echo 1; } elseif (interface_exists($use, false)) { echo 2; }
      $t = class_exists($use, false) ? 'class' : (interface_exists($use, false) ? 'interface' : 'trait');
    }
  }
  function b(\ReflectionMethod $method, string $class): void {
    if (null !== ($r = self::$rt[$class][$method->name] ?? null) && 'x' === $this->patch['force']) { dumpType($r); }
    dumpType($r);
    if (null !== ($r ??= R::MAGIC[$method->name] ?? null) && !$method->hasReturnType()) {
      dumpType($r);
      [$n, $r, $dc, $df] = \is_string($r) ? [$r, $r, '', ''] : $r;
      dumpType($dc);
      if ('' !== $dc && $this->patch['deprecations']) { echo 1; }
    }
  }
  function c(string $f): void {
    $tail = explode('/', $f); $i = \count($tail) - 1;
    while (isset($tail[$i])) { --$i; }
    array_splice($tail, 0, $i + 1);
    dumpType($tail);
    if (!$tail) { return; }
  }
  function d(string $type): void {
    foreach (explode('|', $type) as $type) {
      if (isset(self::$m[$type]) || ('\\' === $type[0] && !$p = strrpos($type, '\\', 1))) { continue; }
      if ('\\' !== $type[0]) { $p = strrpos($type, '\\', 1); }
      echo substr($type, 1 + $p);
    }
  }
  function e(array $loggers): void { $l = 5; foreach ($loggers as $type => $log) { dumpType($type); $l &= ~$type; dumpType(~$type); dumpType($l); } }
  function g(string|array|false|null $fmt): void {
    $fmt ??= $_ENV['X'] ?? $_SERVER['Y'] ?? '';
    dumpType($fmt);
    if (!\is_array($f = $fmt)) {
      dumpType($f); dumpType($fmt);
      $f = (R::IDE[$f] ?? $f) ?: \ini_get('x') ?: get_cfg_var('x') ?: 'file';
      dumpType($f);
      $i = strpos($f, '&') ?: \strlen($f);
      dumpType([substr($f, 0, $i)]); dumpType(preg_split('/x/', substr($f, $i), -1, PREG_SPLIT_DELIM_CAPTURE));
      $fmt = [substr($f, 0, $i)] + preg_split('/x/', substr($f, $i), -1, PREG_SPLIT_DELIM_CAPTURE);
      dumpType($fmt);
    }
    dumpType($fmt);
    $this->fmt = $fmt;
  }
}
