<?php
namespace Strict\Stubbedfunctions;
function servers(\Memcache $m): void {
    $m->addServer('h', 1, true, 1, 1, 15, true, 'strlen');
    $m->addServer('h', 1, true, 1, 1, 15, true, 'strlen', 500);
}
/** @return array<mixed>|null */
function errors(int $flags): ?array { return sqlsrv_errors($flags); }
function refused(): false { return sqlsrv_errors(7); }
