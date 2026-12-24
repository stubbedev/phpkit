<?php

function excerpt(mixed $trace): string
{
    if ($trace['file']) {
        return implode(':', [$trace['file']]);
    }

    return '';
}
