<?php

/** @param resource $stream */
function wrapperData($stream): mixed
{
    return stream_get_meta_data($stream)['wrapper_data'];
}
