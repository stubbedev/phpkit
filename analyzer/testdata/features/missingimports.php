<?php
namespace Missingimports;
/** @phpstan-import-type Foo from \Missingimports\Missing
 * @phpstan-import-type Foo2 from Missing as Renamed
 * @phpstan-import-type A from SomeEnum
 * @phpstan-import-type A from self
 * @phpstan-import-type A from KNOWN as A3
 * @phpstan-import-type A from Known as A2 */
class Importer {
    /** @var Foo */ public $f;
    /** @var list<Renamed> */ public $g;
    /** @param Foo $f
     * @return Renamed */
    public function f($f, $g) { return 1; }
}
/** @phpstan-type A array{a: int} */
class Known {}
enum SomeEnum {}
/** @phpstan-import-type Foo from \Missingimports\Missing
 */
function fn1(): void {}
/** @phpstan-import-type Foo from \Missingimports\Missing
 * @param Foo $x */
function fn2($x): void { echo 1; }
/** @psalm-import-type Foo from \Missingimports\Missing */
class Other { /** @var Foo */ public $f; }
