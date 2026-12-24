<?php
namespace PossiblyClosed;
/** @param resource $a */
function checked($a): void
{
    fclose($a);
    if (is_resource($a)) {
        fwrite($a, 'x');
    }
    var_dump(is_resource($a));
}
/** @param resource $a
 *  @param resource $b */
function maybe($a, $b, bool $c): void
{
    if ($c) {
        fclose($a);
    }
    fwrite($a, 'x');
    if (is_resource($a)) {
        fwrite($a, 'x');
    }
}
/** @param resource $h */
function looped($h, int $n): void
{
    for ($i = 0; $i < $n; $i++) {
        fwrite($h, 'x');
        fclose($h);
    }
}
/** @param resource|null $h */
function guarded($h): void
{
    if ($h !== null) {
        try {
            fwrite($h, 'x');
        } finally {
            fclose($h);
        }
    }
}
