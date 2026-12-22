<?php
namespace Voidreturns;
use function PHPStan\dumpType;
/** @phpstan-type Env array<string, string|\Stringable|false> */
class C {
  /** @var Env */ private array $env = [];
  /** @var array<int, mixed> */ public array $pipes = [];
  /** @var (\Closure('out'|'err', string): bool)|null */ private ?\Closure $cb = null;
  private function v(): void {}
  function r1(): ?array { return $this->v(); }
  function r2(): array { return $this->v(); }
  function r3(): int { return $this->v(); }
  function r4(): ?int { $x = $this->v(); dumpType($x); return $x; }
  function r5() { return $this->v(); }
  function sel(): void {
    $r = $e = []; $w = [$this->pipes[0]];
    if (@stream_select($r, $w, $e, 0, 0) === false) { return; }
    dumpType($r); dumpType($w); dumpType($e);
    foreach ($w as $s) { fwrite($s, 'a'); }
  }
  function sel2(?array $w): void {
    $r = [];  $n = null;
    stream_select($r, $w, $n, 0, 0);
    dumpType($r); dumpType($w); dumpType($n);
  }
  /** @param Env $env */
  function start(array $env = []): void {
    dumpType(array_diff_ukey($this->env, $env, 'strcasecmp'));
    dumpType('\\' === \DIRECTORY_SEPARATOR ? array_diff_ukey($this->env, $env, 'strcasecmp') : $this->env);
    if ($this->env) { $env += '\\' === \DIRECTORY_SEPARATOR ? array_diff_ukey($this->env, $env, 'strcasecmp') : $this->env; }
    dumpType($env);
    $d = '\\' === \DIRECTORY_SEPARATOR ? array_diff_ukey($this->env, $env, 'strcasecmp') : array_diff_key($this->env, $env);
    dumpType($d);
    $env += $d; dumpType($env);
  }
  /** @param Env $env */
  function repl(string $c, array $env): ?string {
    return preg_replace_callback('/"\$\{:([_a-zA-Z]++[_a-zA-Z0-9]*+)\}"/', function ($m) use ($env) {
      if (!isset($env[$m[1]]) || false === $env[$m[1]]) { throw new \Exception; }
      dumpType($env[$m[1]]);
      return (string) $env[$m[1]];
    }, $c);
  }
  /** @param Env $env
   * @param array{string, string} $m */
  function repl2(array $env, array $m): void {
      if (!isset($env[$m[1]]) || false === $env[$m[1]]) { throw new \Exception; }
      dumpType($env[$m[1]]);
  }
  function until(callable $callback): void {
    $prev = $this->cb; $ready = false;
    if ($prev === null) { return; }
    $this->cb = $w = static function (string $type, string $data) use ($prev, $callback, &$ready): bool { dumpType($type); $prev($type, $data); return $ready = $callback($type, $data) || $ready; };
    $this->cb = static function (string $type, string $data) use ($prev): bool { dumpType($type); return $prev($type, $data); };
  }
}
class Msg { public function __construct(public readonly ?string $line, public ?string $l2) {} }
function m(Msg $m): void {
  $x = match ($m->line) { null => 1, default => dumpType($m->line) };
  $x = match ($m->l2) { null => 1, default => dumpType($m->l2) };
  $x = match ($m->l2) { null, 'a' => dumpType($m->l2), 'b' => dumpType($m->l2), default => dumpType($m->l2) };
}
