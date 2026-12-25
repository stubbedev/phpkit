<?php

namespace NullExtensions;

/**
 * @param resource $session
 * @param resource $statement
 */
function accepted($session, $statement, ?string $terminal): void
{
    ssh2_connect('host', 22, null, null);
    ssh2_shell($session, 'vanilla', null, 80, 25, SSH2_TERM_UNIT_CHARS);
    ssh2_shell($session, 'vanilla');
    ssh2_exec($session, 'ls', $terminal, null, 80, 25);
    sqlsrv_fetch_object($statement, null, null, 1, 1);
    sqlsrv_fetch_object($statement);
    sqlsrv_fetch($statement);
    newrelic_start_transaction('name');
}

/**
 * @param resource $session
 * @param resource $statement
 */
function refused($session, $statement): void
{
    ssh2_shell($session, 'vanilla', null, null, null, null);
    ssh2_exec($session, 'ls', null, null, null);
    ssh2_publickey_add($session, 'name', 'blob', null, null);
    sqlsrv_fetch($statement, null, null);
    sqlsrv_fetch_array($statement, SQLSRV_FETCH_ASSOC, null);
    sqlsrv_fetch_object($statement, null, null, null);
    newrelic_start_transaction('name', null);
}
