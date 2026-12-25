<?php

$text = implode('', array_map(chr(...), range(0, 255)));
foreach (['UTF-8', 'Windows-1252'] as $from) {
    foreach (mb_list_encodings() as $to) {
        if (!is_string(@mb_convert_encoding($text, $to, $from))) {
            return false;
        }
    }
}

return (new Symfony\Component\String\ByteString("\xff"))->toByteString('UTF-16LE')->toString() === "\xff\x00";
