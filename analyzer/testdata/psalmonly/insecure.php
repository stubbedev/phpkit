<?php

namespace App\Insecure;

function hashes(string $text): void
{
    echo md5($text), sha1_file($text), hash('MD5', $text), hash(data: $text, algo: 'sha1'), openssl_digest($text, 'md4');
    echo hash('sha256', $text), hash($text, $text);
}

function ciphers(string $text): void
{
    echo openssl_encrypt($text, 'aes-128-ecb', $text), openssl_decrypt($text, 'DES-CBC', $text);
    echo openssl_encrypt($text, 'aes-256-gcm', $text);
}

function seeds(int $seed): void
{
    mt_srand($seed);
    new \Random\Engine\Mt19937(1);
    mt_srand();
    mt_srand(null);
    new \Random\Engine\Mt19937();
}

function cookies(bool $secure): void
{
    setcookie('a');
    setcookie('a', '', 0, '', '', false);
    setrawcookie('a', '', ['path' => '/']);
    setcookie('a', '', 0, '', '', $secure);
    setcookie('a', '', ['secure' => true]);
}

function documents(string $xml): void
{
    simplexml_load_string($xml, \SimpleXMLElement::class, LIBXML_NOENT);
    (new \DOMDocument())->loadXML($xml, LIBXML_DTDLOAD | LIBXML_NONET);
    simplexml_load_string($xml, \SimpleXMLElement::class, LIBXML_NONET);
}
