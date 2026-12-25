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

/**
 * @param resource $session
 * @param resource $message
 */
function acceptedDefaults($session, $message): void
{
    mailparse_msg_extract_part($message, 'body', null);
    mailparse_msg_extract_part_file($message, 'file', null);
    mailparse_msg_extract_whole_part_file($message, 'file', null);
    ssh2_auth_hostbased_file($session, 'user', 'host', 'public', 'private', null, null);
    (new \parallel\Sync(null))->set(null);
    $documents = null;
    yaml_parse('a: 1', 0, $documents);
    $flags = null;
    (new \Memcache())->get('key', $flags);
    $plain = null;
    (new \gnupg())->verify('text', false, $plain);
    (new \Ds\Map())->get('key', null);
    (new \Ds\Vector([1]))->reduce(static fn ($carry, int $value): int => $value, null);
    new \Ds\Pair(null, null);
}

/**
 * @param resource $session
 * @param resource $statement
 */
function refusedDefaults($session, $statement, \PgSql\Connection $connection): void
{
    sqlsrv_fetch_array($statement, null);
    sqlsrv_get_field($statement, 0, null);
    gnupg_init(null);
    new \gnupg(null);
    ssh2_auth_pubkey($session, 'user', 'public', 'private', null);
    ssh2_auth_pubkey_file($session, 'user', 'public', 'private', null);
    ssh2_fingerprint($session, null);
    ssh2_forward_listen($session, 1, null);
    ssh2_shell($session, null);
    ssh2_scp_send($session, 'from', 'to', null);
    ssh2_sftp_mkdir($session, 'directory', null, null);
    pg_lo_import($connection, null);
    pg_lo_import($connection, 'file', null);
    pg_lo_export($connection, null, null);
    (new \Memcache())->set('key', 1, null, null);
    (new \Memcache())->getstats(null);
    (new \MemcachePool())->addserver('host', 11211, 0, true, null);
}

/**
 * @param \Ds\Vector<int> $vector
 * @param \Ds\Deque<int> $deque
 * @param \Ds\Sequence<int> $sequence
 * @param \Ds\Map<string, int> $map
 * @param \Ds\Set<int> $set
 */
function filtersOfDs(\Ds\Vector $vector, \Ds\Deque $deque, \Ds\Sequence $sequence, \Ds\Map $map, \Ds\Set $set): int
{
    $refused = [$vector->filter(null), $deque->filter(null), $sequence->filter(null), $map->filter(null), $set->filter(null)];
    $taken = [$vector->filter(), $map->filter(), $set->filter(static fn (int $value): bool => $value > 1), $vector->sorted(null)];

    return count($refused) + count($taken);
}

function failuresOfGnupg(\gnupg $keys, string $pattern): bool
{
    $keys->keyinfo($pattern, []);
    $trusted = $keys->gettrustlist($pattern);
    $signed = $keys->listsignatures($pattern);

    return $trusted === false && ($signed === false || $signed === null);
}

function valueOfSync(\parallel\Sync $sync): bool
{
    return $sync->get() === null;
}
