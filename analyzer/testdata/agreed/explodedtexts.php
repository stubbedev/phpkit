<?php
namespace Agreed\Explodedtexts;
/** @param 'a,b'|'c' $u
 * @param ','|';' $sep */
function f(string $u, string $sep, bool $b): void {
    \Agreed\shown(explode(',', $u));
    \Agreed\shown(explode(',', $u, 1));
    \Agreed\shown(explode(',', $u, 0));
    \Agreed\shown(explode(',', 'a,b,c', 2));
    \Agreed\shown(explode(',', 'a,b,c', -1));
    \Agreed\shown(explode(',', 'a,b,c', -5));
    \Agreed\shown(explode(',', ''));
    \Agreed\shown(explode($sep, 'a;b'));
    \Agreed\shown(explode(',', $b ? 'x' : $sep));
    \Agreed\shown(explode('\\', \ArrayObject::class));
    \Agreed\shown(explode(',', $u . $sep . $u));
}
