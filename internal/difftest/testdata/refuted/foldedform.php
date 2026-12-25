<?php

use Symfony\Component\String\UnicodeString;

return !defined('Normalizer::NFKC_CF')
    || is_int(Normalizer::NFKC_CF) && (string) (new UnicodeString('ÀB'))->folded() === 'àb';
