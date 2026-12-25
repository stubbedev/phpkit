<?php
namespace Strict\Intervaltexts;
/** @param numeric-string $n */
function num(string $n): void {}
function g(\DateInterval $i): void {
    num($i->format('%R%y'));
    num($i->format('%y%m'));
    num($i->format('%y'));
}
