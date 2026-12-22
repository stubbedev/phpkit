<?php
namespace Pairdivision;
use function PHPStan\dumpType;
/** @template TV */
class C {
    /** @param TV $v */
    public function r1($v): mixed { dumpType($v[1]); return $v[1] ? $v[0] / $v[1] : null; }
    /** @param non-empty-array|TV $v */
    public function r2($v): mixed { dumpType($v[1]);  if ($v[1]) { dumpType($v[1]); dumpType($v[0]); } return $v[1] ? $v[0] / $v[1] : null; }
    /** @param mixed $v */
    public function r3($v): mixed { return $v[1] ? $v[0] / $v[1] : null; }
}
