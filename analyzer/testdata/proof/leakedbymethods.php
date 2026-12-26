<?php

namespace LeakedByMethods;

use Random\Randomizer;

function token(Randomizer $r, int $n): string { return $r->getBytes($n); }
function usesToken(Randomizer $r): string { return token($r, 5); }

function throughNew(int $n): string { return (new Randomizer())->getBytes($n); }
function usesThroughNew(): string { return throughNew(5); }

function throughVariable(int $n): string { $r = new Randomizer(); return $r->getBytes($n); }
function usesThroughVariable(): string { return throughVariable(5); }

function sized(int $n): \SplFixedArray { return new \SplFixedArray($n); }
function usesSized(): \SplFixedArray { return sized(5); }

function named(int $n): string { return str_repeat(times: $n, string: '-'); }
function usesNamed(): string { return named(5); }

/** @return array<mixed> */
function picked(array $items, int $n): array { return (new Randomizer())->pickArrayKeys($items, $n); }
/** @return array<mixed> */
function usesPicked(): array { return picked([1], 1); }

final class Tokens
{
    private Randomizer $randomizer;
    public function __construct() { $this->randomizer = new Randomizer(); }
    public function next(int $n): string { return $this->randomizer->getBytes($n); }
    public static function made(int $n): string { return (new self())->randomizer->getBytes($n); }
}
function usesNext(): string { return (new Tokens())->next(5); }
function usesMade(): string { return Tokens::made(5); }

final class Sized extends \SplFixedArray
{
    public function __construct(int $n) { parent::__construct($n); }
}
function usesParent(): Sized { return new Sized(5); }

function fixed(Randomizer $r): string { return $r->getBytes(5); }
function usesFixed(Randomizer $r): string { return fixed($r); }

/** @param positive-int $n */
function documented(Randomizer $r, int $n): string { return $r->getBytes($n); }
function usesDocumented(Randomizer $r): string { return documented($r, 5); }

function guarded(Randomizer $r, int $n): string { return $n < 1 ? '' : $r->getBytes($n); }
function usesGuarded(Randomizer $r): string { return guarded($r, 5); }

function caught(Randomizer $r, int $n): string
{
    try {
        return $r->getBytes($n);
    } catch (\ValueError) {
        return '';
    }
}
function usesCaught(Randomizer $r): string { return caught($r, 5); }

/** @throws \ValueError */
function declared(Randomizer $r, int $n): string { return $r->getBytes($n); }
/** @throws \ValueError */
function usesDeclared(Randomizer $r): string { return declared($r, 5); }

final class Own { public function getBytes(int $n): string { return (string) $n; } }
function own(Own $r, int $n): string { return $r->getBytes($n); }
function usesOwn(): string { return own(new Own(), 5); }
