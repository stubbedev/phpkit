<?php

final class Settings
{
    private const PREFIX = 'assert.';

    /** @param 'assert.bail'|'assert.warning' $either
     *  @param 'assert.bail'|'precision' $one */
    public function changed(string $either, string $one, string $any): void
    {
        ini_set('assert.active', 1);
        ini_alter('assert.exception', '0');
        ini_set(self::PREFIX . 'callback', $any);
        ini_set(value: '1', option: 'session.use_trans_sid');
        ini_set('session.sid_length', 32);
        ini_set('filter.default', 'unsafe_raw');
        ini_set('auto_detect_line_endings', true);
        ini_alter('report_memleaks', false);
        ini_set('intl.error_level', E_WARNING);
        ini_set('mbstring.internal_encoding', 'UTF-8');
        ini_set('iconv.output_encoding', 'UTF-8');
        ini_set($either, '1');

        ini_set($one, '1');
        ini_set($any, '1');
        ini_set('Assert.Active', '1');
        ini_set('zend.assertions', 1);
        ini_set('session.gc_maxlifetime', 10);
        ini_get('assert.active');
        ini_restore('assert.active');
        if (version_compare(PHP_VERSION, '8.3', '<')) {
            ini_set('assert.active', 1);
        }
    }
}
