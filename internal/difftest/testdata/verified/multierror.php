<?php

function multiError(int $code): string
{
    return sprintf('%s (%d)', (string) curl_multi_strerror($code), $code);
}
