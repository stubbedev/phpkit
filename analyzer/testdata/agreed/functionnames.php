<?php
namespace Agreed\Functionnames;
use function Agreed\shown;
/** @template T */
class Rows {
    /** @param (callable(T): mixed)|string $by */
    public function by(callable|string $by): void {}
    /** @param (callable(T): mixed)|int $by */
    public function called($by): void {}
}
/** @extends Rows<int> */
class Others extends Rows {}
/** @param Rows<int>|Others $either
 * @param Rows<int> $rows */
function names($either, Rows $rows): void {
    $rows->by('sort');
    $rows->by('count');
    $either->by('sort');
    $rows->called('sort');
}
