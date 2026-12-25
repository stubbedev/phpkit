<?php
namespace Agreed\Stubbedfunctions;
class E { /** @param bool $errors */ public function __construct($errors = false) { } }
function errors(int $n): void {
    $e = sqlsrv_errors();
    \Agreed\shown($e);
    new E(sqlsrv_errors());
    new E($e);
    \Agreed\shown(sqlsrv_errors(SQLSRV_ERR_ERRORS));
    \Agreed\shown(sqlsrv_errors($n));
    \Agreed\shown(sqlsrv_errors(7));
}
function lengths($bz): void {
    \Agreed\shown(bzread($bz, 512));
    bzread($bz, 0);
    bzread($bz, -1);
}
function shared(): void {
    apc_add(['a' => 1], null, 5);
    \Agreed\shown(apc_add(['a' => 1], null, 5));
    \Agreed\shown(apc_add('a', 1, 5));
    apc_add(5.5, 1, 5);
    \Agreed\shown(apc_exists('a'));
    \Agreed\shown(apc_exists(['a']));
    \Agreed\shown(apc_store('a', 1));
}
/** @param \PgSql\Connection $connection */
function connected($connection): void {
    pg_execute('statement', [1]);
    pg_execute($connection, 'statement', [1]);
    pg_query_params('select $1', [1]);
    pg_query_params($connection, 'select $1', [1]);
    pg_execute(5, [1]);
}
