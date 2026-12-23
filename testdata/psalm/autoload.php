<?php

declare(strict_types=1);

// Composer loads a file once per process, and Psalm has loaded its own copies of
// the packages it shares with the corpus.
unset($GLOBALS['__composer_autoload_files']);

require __DIR__ . '/../corpus/vendor/autoload.php';
