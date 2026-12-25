<?php

/** @param resource $stream */
function ended($stream): bool
{
    return stream_get_meta_data($stream)['eof'];
}
