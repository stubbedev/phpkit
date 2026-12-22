<?php
namespace Runtimeconstants;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
\define('RND', \rand(0, 1));
\define('ENVV', \getenv('x'));
\define('LIT', 5);
\define('CC', LIT + 1);
const K2 = \PHP_VERSION_ID > 80000;
class Kx {
const B = \PHP_VERSION_ID > 90000 || \PHP_INT_SIZE < 8;
const C = [1] + [2, 3];
const TT = \PHP_OS_FAMILY === 'Windows' ? 'w' : 'l';
const Q = ['a' => 1]['a'];
}
$newId = -1;
foreach (['T_AA', 'T_BB'] as $t) { if (!\defined($t)) { \define($t, $newId); $newId--; } }
function f(): void {
    show(\LIT);
    show(\CC);
    show(K);
    show(Kx::T);
    show(Kx::E);
    show(Kx::CC);
    show(Kx::TT);
    show(Kx::Z);
}
