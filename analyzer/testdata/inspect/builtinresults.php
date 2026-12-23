<?php

namespace BuiltinResults;

/**
 * @param array<string, int> $entries
 * @param resource $stream
 */
function results(array $entries, $stream, string $file, bool $binary): array
{
    return [
        session_get_cookie_params(),
        stream_get_meta_data($stream),
        stream_context_get_params($stream),
        apcu_add($entries),
        md5_file($file),
        md5_file($file, true),
        sha1_file($file, $binary),
        brotli_compress_init(),
        brotli_uncompress_init(),
        \Brotli\compress_init(),
        \Brotli\uncompress_init(),
        lzf_compress($file),
        mailparse_uudecode_all($stream),
        sqlsrv_errors(),
        swoole_get_object_by_handle(1),
        swoole_timer_info(1),
        xhprof_disable(),
        xhprof_sample_disable(),
    ];
}
