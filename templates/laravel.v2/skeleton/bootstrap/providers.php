<?php

return [
    App\Providers\AppServiceProvider::class,
    // Compiler-managed bindings for the declared services (RFC-0019): the
    // class is generated as an app-scope overlay on every build.
    App\Providers\SccServiceProvider::class,
];
