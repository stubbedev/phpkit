<?php

$words = $text = $list = false;
@$words[5] <<= 4;
@$text[0] = 'a';
@$list[] = 1;

return is_array($words) && is_array($text) && is_array($list);
