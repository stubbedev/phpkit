<?php
namespace Compoundstringoffsets;
/** @template T */
class C {
    /** @param T $t
     *  @param T|array<mixed> $ta
     *  @param T|string $ts
     *  @param T|null $tn
     *  @param T|\ArrayObject<int, int> $to
     *  @param mixed $m
     *  @param T|int $ti
     *  @param T|array<mixed>|null $tan */
    public function r($t, $ta, $ts, $tn, $to, $m, $ti, $tan): void {
      $t[0] .= 'a';
      $ta[0] .= 'a';
      $ts[0] .= 'a';
      $tn[0] .= 'a';
      $to[0] .= 'a';
      $m[0] .= 'a';
      $ti[0] .= 'a';
      $tan[0] .= 'a';
    }
    /** @param T|array<mixed> $ta */
    public function s($ta): void { $ta['k'] .= 'a'; }
    /** @param T|array<mixed> $ta */
    public function u($ta, string $k): void { $ta[$k] .= 'a'; }
    /** @param T|array<mixed> $ta */
    public function v($ta): void { $ta[0]++; }
    /** @param T|array<mixed> $ta */
    public function w($ta): void { $ta[0] ??= 1; }
    /** @param T|array<mixed> $ta */
    public function x($ta): void { $ta[0][1] .= 'a'; }
}
