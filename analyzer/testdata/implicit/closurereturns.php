<?php
namespace Closurereturns;
class U {
  public function tl(\Transliterator $t, \IntlDateFormatter $d): void {
    $f = static fn (array $m): string => $t->transliterate($m[0]);
    $f = static fn (string $m): string => $t->transliterate($m);
    $f = static function (array $m) use ($t): string { return $t->transliterate($m[0]); };
    $f = static fn (int $m): string => $d->format($m);
    $f = static fn (int $m): string => file_get_contents('a');
    $f = static fn (int $m): string => preg_replace('a', 'b', 'c');
    $f = static fn (int $m): string => $this->nf();
    $f = fn (int $m): string => $this->nf();
    $f = function (int $m): string { return $this->nf(); };
    $f = function (int $m): string { return $this->nn(); };
    $f = fn (int $m): string => $this->nn();
    $f = fn (int $m): string => 1;
    $x = $t->transliterate('a'); strlen($x);
  }
  private function nf(): string|false { return rand() ? 'a' : false; }
  private function nn(): string|null { return rand() ? 'a' : null; }
  public function m(\Transliterator $t): string { return $t->transliterate('a'); }
}
class AF {
  public function v(): void {}
  /** @return never */
  public function n(): never { exit; }
  public function a(): void {
    $f = fn (): void => $this->v();
    $f = fn (): void => strlen('a');
    $f = fn (): void => $this->a = 1;
    $f = fn (): never => $this->n();
    $f = fn (): never => throw new \Exception;
    $f = fn (): never => 1;
    $f = fn (): int => throw new \Exception;
    $f = fn (): static => $this;
    $f = fn (): self => new static;
    $f = fn (): \Generator => yield 1;
    $f = fn (): iterable => yield 1;
    $f = fn (): int => yield 1;
    $f = fn (): ?int => null;
    $f = fn (): array => ['a' => 1];
    $f = fn (): bool => 0;
    $f = fn (): float => 1;
    $f = fn (): callable => 'strlen';
    $f = fn (): int => fn (): string => 1;
    $f = fn (): \Closure => fn (): string => 1;
    $f = fn (mixed $m): int => $m;
    $f = fn ($m): int => $m;
    $f = fn (?int $m): int => $m;
    $f = fn (int|string $m): int => $m;
    array_map(fn ($m): int => $m, ['a']);
    array_map(fn ($m): string => $m, ['a']);
    $f = function ($m): int { return $m; };
    $f = fn (): int => $this->v();
    $f = fn () => $this->v();
  }
}
