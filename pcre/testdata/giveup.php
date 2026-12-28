<?php

foreach (json_decode(stream_get_contents(STDIN), true, 512, JSON_THROW_ON_ERROR) as $case) {
    ini_set('pcre.jit', $case['JIT'] ? '1' : '0');
    $matched = preg_match($case['Pattern'], $case['Input']);
    if ($matched !== false || preg_last_error() !== PREG_BACKTRACK_LIMIT_ERROR) {
        printf("%s: %s with%s JIT on %s\n", $case['Pattern'], preg_last_error_msg(), $case['JIT'] ? '' : 'out', $case['Input']);
    }
}
