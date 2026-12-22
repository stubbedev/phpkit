<?php
namespace Inlineproperties;
use function PHPStan\dumpType;
/** @phpstan-type Env array<string, string|\Stringable|false> */
class C {
  /** @var Env */ private array $env = [];
  /** @var Env */ private static array $senv = [];
  /** @var Env */ private const KE = [];
  function __construct(/** @var Env */ private array $p = []) {}
  /** @return Env */
  function get(): array { return $this->env; }
  /** @param Env $env */
  function start(array $env = []): void {
    dumpType($this->env); dumpType(self::$senv); dumpType($this->p); dumpType($this->get()); dumpType(self::KE);
    dumpType(array_diff_key($this->env, $env));
    dumpType(array_diff_key($env, $env));
    dumpType($env + $this->env);
    foreach ($this->env as $k => $v) { dumpType($k); dumpType($v); }
    dumpType($this->env['a']);
    $x = $this->env; $x['a'] = 'b'; dumpType($x);
    if ($this->env) { dumpType($this->env); }
    dumpType(isset($this->env['a']) ? $this->env['a'] : null);
  }
}
class D { function m(C $c): void { dumpType($c->get()); dumpType(array_diff_key($c->get(), [])); } }
