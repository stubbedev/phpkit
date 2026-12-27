<?php

declare(strict_types=1);

namespace EncryptionErrors;

use MongoDB\BSON\Binary;
use MongoDB\Driver\ClientEncryption;
use MongoDB\Driver\Exception\ConnectionTimeoutException;
use MongoDB\Driver\Exception\EncryptionException;
use MongoDB\Driver\Exception\RuntimeException;

function reachable(ClientEncryption $encryption): bool
{
    try {
        $encryption->getKeys();
    } catch (ConnectionTimeoutException) {
        return false;
    }
    return true;
}

function keyNamed(ClientEncryption $encryption, string $name): ?object
{
    try {
        return $encryption->getKeyByAltName($name);
    } catch (RuntimeException) {
        return null;
    }
}

function expressible(ClientEncryption $encryption): bool
{
    try {
        $encryption->encryptExpression([]);
    } catch (EncryptionException) {
        return false;
    }
    return true;
}

function forget(ClientEncryption $encryption, Binary $key): bool
{
    try {
        $encryption->deleteKey($key);
    } catch (ConnectionTimeoutException) {
        return false;
    }
    return true;
}
