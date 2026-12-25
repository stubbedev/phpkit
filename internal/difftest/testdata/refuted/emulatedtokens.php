<?php

$file = (new ReflectionClass(PhpParser\ParserFactory::class))->getFileName();
$source = file_get_contents(dirname($file).'/compatibility_tokens.php');
$renamed = str_replace(['namespace PhpParser;', 'PhpParser\\defineCompatibilityTokens', "'T_", '<?php declare(strict_types=1);'], ['namespace EmulatedTokens;', 'EmulatedTokens\\defineCompatibilityTokens', "'EMULATED_T_", ''], $source);
define('EMULATED_T_MATCH', -1);
eval($renamed);

return EMULATED_T_NAME_QUALIFIED === -2 && EMULATED_T_NAME_FULLY_QUALIFIED === -3;
