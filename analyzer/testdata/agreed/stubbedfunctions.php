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
