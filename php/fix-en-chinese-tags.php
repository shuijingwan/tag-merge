<?php
/** Retired standalone mutation entry. The translation pipeline owns the live rules. */
if ( PHP_SAPI !== 'cli' ) {
    http_response_code(404);
    exit;
}
fwrite(STDERR, "This legacy mutation entry is retired. Use the shared SWQ Multilingual Relations WP-CLI commands.\n"
    . "See the repository README for translate-terms, merge-tags preview, execution and resume.\n");
exit(2);
