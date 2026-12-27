<?php

namespace MongoEncryption;

use MongoDB\Driver\ClientEncryption;
use MongoDB\Driver\Manager;

/** @param array<string, mixed> $kms */
function providers(Manager $m, array $kms): ClientEncryption { return new ClientEncryption(['keyVaultClient' => $m, 'keyVaultNamespace' => 'a.b', 'kmsProviders' => $kms]); }
function tls(Manager $m, string $k): ClientEncryption { return new ClientEncryption(['keyVaultClient' => $m, 'keyVaultNamespace' => 'a.b', 'kmsProviders' => [], 'tlsOptions' => [$k => []]]); }
function created(Manager $m, string $k): ClientEncryption { return $m->createClientEncryption(['keyVaultClient' => $m, 'keyVaultNamespace' => 'a.b', 'kmsProviders' => [$k => []]]); }
function expiring(Manager $m, string $k): ClientEncryption { return $m->createClientEncryption(['keyVaultClient' => $m, 'keyVaultNamespace' => 'a.b', 'kmsProviders' => [], $k => 1]); }
function masterKey(ClientEncryption $c, string $k): void { $c->createDataKey('local', ['masterKey' => [$k => 'a']]); }
function altNames(ClientEncryption $c, string $k): void { $c->createDataKey('local', ['keyAltNames' => [$k => 'a']]); }
function value(ClientEncryption $c, string $k): void { $c->encrypt([$k => 1]); }
function text(ClientEncryption $c, string $k): void { $c->encrypt($k); }
function rangeFrom(ClientEncryption $c, string $k): void { $c->encrypt(1, ['rangeOpts' => ['min' => [$k => 1]]]); }
function rangeTo(ClientEncryption $c, string $k): void { $c->encryptExpression([], ['rangeOpts' => ['max' => [$k => 1]]]); }
function rangeName(ClientEncryption $c, string $k): void { $c->encrypt(1, ['rangeOpts' => ['sparsity' => 1, 'trimFactor' => [$k => 1]]]); }
/** @param array{rangeOpts?: array{min?: int, max?: int}} $options */
function rangeOfInts(ClientEncryption $c, array $options): void { $c->encrypt(1, $options); }
/** @param array{rangeOpts?: array<string, array<string, int>>} $options */
function rangeOfAny(ClientEncryption $c, array $options): void { $c->encrypt(1, $options); }
function expression(ClientEncryption $c, string $k): void { $c->encryptExpression([$k => 1]); }
function filter(ClientEncryption $c, string $k): void { $c->rewrapManyDataKey([$k => 1]); }
function rewrapped(ClientEncryption $c, string $k): void { $c->rewrapManyDataKey([], ['provider' => 'aws', 'masterKey' => [$k => 1]]); }
function schema(string $k): Manager { return new Manager(null, [], ['autoEncryption' => ['schemaMap' => [$k => []]]]); }
function fields(string $k): Manager { return new Manager(null, [], ['autoEncryption' => ['encryptedFieldsMap' => ['a.b' => [$k => 1]]]]); }
function extra(string $k): Manager { return new Manager(null, [], ['autoEncryption' => ['extraOptions' => [$k => 1]]]); }
function named(string $k): Manager { return new Manager(null, [], [$k => 1, 'autoEncryption' => [$k => 1]]); }
function literal(): Manager { return new Manager(null, [], ['autoEncryption' => ['extraOptions' => ['mongocryptdBypassSpawn' => true]]]); }
