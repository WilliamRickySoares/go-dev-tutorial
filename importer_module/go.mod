module hello

go 1.26.1

// Indica a localização do módulo 'imported_module'
replace greetings => ../imported_module 


require greetings v0.0.0-00010101000000-000000000000
