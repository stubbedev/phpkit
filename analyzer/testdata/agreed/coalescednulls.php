<?php
namespace Agreed\Coalescednulls;
class C { public ?array $n = null;
 /** @return mixed[] */ static function all(): array { return []; }
 function a(mixed $m, array $r): void {     }
 function b(mixed $m): void { $this->n = $m; \Agreed\shown($this->n); }
 function c(mixed $m): void { $this->n = $m ?? []; \Agreed\shown($this->n); }
 function d(mixed $m): void { $this->n ??= $m; \Agreed\shown($this->n); }
 function e(mixed $m): void { $this->n ??= $m ?? []; \Agreed\shown($this->n); }
 function f(): void {  }
 function v(): void {} function w(): ?int { return $this->v(); } function w2(): int { return $this->v(); } function w3(): null { return $this->v(); } function w4(): int|string|null { return $this->v(); }
 /** @return ?int */ function w5() { return $this->v(); }
 function w7(): mixed { return $this->v(); }
}
