<?php
namespace RefusedValues;
/** @param array<mixed> $lines */
function written(array $lines): void { file_put_contents('php://memory', $lines); }
/** @param list<string> $lines */
function writtenLines(array $lines): void { file_put_contents('php://memory', $lines); file_put_contents('php://memory', 'a'); }
function hashed(): void { sodium_crypto_pwhash_str('', 1, 8192); }
function hashedWord(): void { sodium_crypto_pwhash_str('a', 1, 8192); }
function based(int $base): string { return gmp_strval(5, $base); }
function basedHexadecimal(): string { return gmp_strval(5, 16) . gmp_strval(5, -36); }
/** @param array<mixed> $options */
function started(array $options): bool { return session_start($options); }
function startedToRead(): bool { return session_start(['read_and_close' => true]); }
/** @param array<int> $filters */
function filtered(array $filters): mixed { return filter_var_array(['a' => 1], $filters); }
function filteredByName(): mixed { return filter_var_array(['a' => 1], ['a' => FILTER_VALIDATE_INT]); }
function parsed(string $url): mixed { return yaml_parse_url($url); }
/** @param resource $process */
function ended($process): bool { return proc_terminate($process); }
function tagged(int $length): string|false { $tag = null; return openssl_encrypt('a', 'aes-128-gcm', 'k', 0, '123456789012', $tag, '', $length); }
function encoded(string $text): string { return mb_encode_mimeheader($text, null) . mb_encode_mimeheader($text) . mb_encode_mimeheader($text, 'UTF-8', 'Q'); }
function validated(\DOMDocument $document, string $file): bool { return $document->relaxNGValidate($file) && $document->schemaValidate('a.xsd'); }
function writtenTo(string $file): void { file_put_contents($file, 'a'); }
/** @param resource $source */
function copied($source, \Exception $failure): void { file_put_contents('php://memory', $source); file_put_contents('php://memory', $failure); file_put_contents('php://memory', [1, null, $failure]); }
