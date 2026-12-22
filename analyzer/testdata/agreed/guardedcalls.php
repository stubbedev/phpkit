<?php
namespace Agreed\Guardedcalls;
class P { protected static ?\Countable $o = null; protected static function output(): \Countable { return self::$o ??= new \ArrayObject; }
 static function content(): string { if (!static::output() instanceof \ArrayObject) { throw new \Exception; } return static::output()->getArrayCopy()['a']; }
 function cap(): int { return method_exists(static::output(), 'nl') ? static::output()->nl() : 1; }
 function w(string $m): void { match (true) { method_exists(static::output(), 'wd') => static::output()->wd($m), method_exists(static::output(), 'go') => static::output()->go()->write($m), default => null }; }
 /** @param \Countable&\Traversable<int,int> $t */ function tr(\Countable $t): mixed { if ($t instanceof \ArrayObject || method_exists($t, 'gf')) { return $t->gf(); } return 1; }
 private \Countable $z; function tz(): mixed { if ($this->z instanceof \ArrayObject || method_exists($this->z, 'gf')) { return $this->z->gf(); } return 1; }
 /** @param object $m */ function dyn(object $m, $a): void { $method = $m instanceof \ArrayObject ? 'count' : '__invoke'; $m->{$method}($a); }
 function am(\Countable $c, $a): void { $method = method_exists($c, '__invoke') ? '__invoke' : 'valid'; $c->{$method}($a); }
}
