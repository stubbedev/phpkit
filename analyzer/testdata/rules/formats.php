<?php

namespace Formats;

/**
 * @param 'a %s'|'b %s %s' $u
 * @param array{string}|array{string, int} $sh
 * @param array{0: string, 1?: int} $op
 * @param list<string> $l
 * @param array{0: string, 1: int} $two
 */
function f(string $s, string $u, array $sh, array $op, array $l, array $two, bool $b): void {
    echo sprintf('%s %s', $s);
    echo sprintf('%s', $s, $s);
    echo sprintf('%s', $s);
    echo sprintf('100%%', $s);
    echo sprintf('%2$s %1$s', $s);
    echo sprintf('%2$s', $s, $s);
    echo sprintf('%*d', 5, 1);
    echo sprintf('%*d', 5);
    echo sprintf('%.*f', 5, 1.0);
    echo sprintf('%ld', 5);
    echo sprintf('%y', 5);
    echo sprintf('%', 5);
    echo sprintf("%'010d", 5);
    echo sprintf('%h', 5);
    echo sprintf('%0$s', 5);
    echo sprintf($u, $s);
    echo sprintf($u, $s, $s);
    echo sprintf($u, $s, $s, $s);
    echo sprintf($s, $s, $s, $s);
    echo sprintf('%s %s', ...$l);
    echo sprintf('nothing');
    echo sprintf($b ? '%s' : $s, 1, 2);
    printf('%s %s', $s);
    printf('% 5d', 1);
    printf('%5%', 1);
    printf('%-5s|%+d', 1, 2);
    printf(format: '%s %s', values: 1);
    echo vsprintf('%s %s', [$s]);
    echo vsprintf('%s %s', [$s, $s]);
    echo vsprintf('%s %s', $l);
    echo vsprintf('%s', $sh);
    echo vsprintf('%s %s', $op);
    echo vsprintf($u, $op);
    echo vsprintf($u, $two);
    echo vsprintf($u, $sh);
    echo vsprintf('no', $l);
    echo vsprintf('no', $two);
    echo vsprintf('no', $op);
    echo vsprintf('%y', $l);
    vprintf('%s', []);
    vprintf(values: [1], format: '%s %s');
    sscanf($s, '%d %d', $x);
    sscanf($s, '%d %d', $x, $y);
    sscanf($s, '%d');
    sscanf($s, '%*d %d', $x);
    sscanf($s, '%[a-z]%s', $x);
    sscanf($s, '%[^]]%s', $x);
    sscanf($s, '%[]a]%s', $x);
    sscanf($s, '%y', $x);
    sscanf($s, '%5c%%%n', $x);
    sscanf($s, '%ld%hd%Lf', $x);
    sscanf($s, '%1$d', $x);
    sscanf($s, '%2$d %1$d', $x);
    sscanf($s, '%i%D%o%u%x%X%e%E%f%g', $x);
    \SPRINTF('%s %s', 1);
}
