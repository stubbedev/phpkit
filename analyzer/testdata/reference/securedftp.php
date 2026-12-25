<?php

declare(strict_types=1);

namespace SecuredFtp;

function connected(string $host): \FTP\Connection
{
    $connection = ftp_ssl_connect($host, 21, 30);
    if ($connection === false) {
        throw new \RuntimeException($host);
    }
    return $connection;
}

function unchecked(string $host): \FTP\Connection
{
    return ftp_ssl_connect($host);
}

function misused(int $host): void
{
    ftp_ssl_connect($host);
    ftp_ssl_connect();
}
