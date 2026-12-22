<?php
namespace Promoteddocs;
use function PHPStan\dumpType;
class P {
  function __construct(/** @var list<int> */ private array $p = [], /** @var list<int> */ public $q = [], /** @var list<int> $r */ protected array $r = [], /** @var ?positive-int */ protected ?int $t = null) { dumpType($p, $q, $r, $t); dumpType($this->p, $this->q, $this->r, $this->t); $p = ['a']; }
  function f(): void { dumpType($this->p, $this->q, $this->r, $this->t); }
}
/** @template T */
class G {
  /** @param array<string> $b */
  function __construct(/** @var T */ private mixed $p, /** @var array<int> */ private array $b) { dumpType($p, $b, $this->b); }
}
class Q extends P {}
class R { function __construct(/** @var array */ private array $p, /** @var array<int> */ private readonly array $r) {} }
/** @param array<int, string> $s */
function f(array $s): void { new P(['a']); new P([], ['a']); new P([], [], ['a']); new P([], [], [], -1); new Q(['a']); dumpType(new G(1, ['a'])); new G(1, [1]); new P($s); new R([], ['a']); }
