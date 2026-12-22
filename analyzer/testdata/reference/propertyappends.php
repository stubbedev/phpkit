<?php
namespace Propertyappends;
use function PHPStan\dumpType;
class C {
    /** @var array[]|self[] */
    private array $a = [];
    /** @var int[]|string[] */
    private array $b = [];
    /** @var array<int, int>|array<int, string> */
    private array $c = [];
    /** @var resource[]|\CurlHandle[] */
    private array $d = [];
    /** @var list<int>|list<string> */
    private array $e = [];
    /** @var array{int}|list<string> */
    private array $f = [];
    /** @param int[]|self[] $p
     *  @param array<int, int>|array<int, string> $q
     *  @param int|string $r
     *  @param array[] $s */
    function r($p, $q, $r, \CurlHandle $h, array $s): void {
      dumpType($this->a); dumpType($this->b); dumpType($this->c); dumpType($this->d); dumpType($this->e); dumpType($this->f);
      dumpType($p); dumpType($q);
    }
    /** @param int|string $r */
    function s($r): void { $this->b[] = $r; }
    /** @param int|string $r */
    function t($r): void { $this->c[] = $r; }
    /** @param int|string $r */
    function t1($r): void { $this->c[] = 1; }
    /** @param int|string $r */
    function u($r): void { $this->b = [1, 'a']; }
    /** @param int|string $r */
    function v($r): void { $this->c = [1, 'a']; }
    /** @param int|string $r */
    function w($r): void { $this->e = [1, 'a']; }
    /** @param int|string $r */
    function x($r): void { $this->e = [$r]; }
    /** @param int|string $r */
    function y($r): void { $this->b = [$r]; }
    function z(\CurlHandle $r): void { $this->d[] = $r; }
}
