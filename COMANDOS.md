PRUEBA 1 -----------------------------------------------------------------------------------------------------------------------------------------------------------------

go run memoria.go ./config/prueba1.config.json

go run kernel.go PLANI_CORTO_PLAZO 0 ./config/prueba1.config.json

go run cpu.go "1" ./config/prueba12.config.json

go run cpu.go "2" ./config/prueba1b.config.json

go run io.go "DISCO" ./config/io.config.json

go run io.go "DISCO" ./config/prueba6b.config.json

PRUEBA 2 -----------------------------------------------------------------------------------------------------------------------------------------------------------------

go run memoria.go ./config/prueba2.config.json

go run kernel.go PLANI_LYM_PLAZO 0 ./config/prueba245.config.json

go run cpu.go "1" ./config/prueba12.config.json

go run io.go "DISCO" ./config/io.config.json

PRUEBA 3 -----------------------------------------------------------------------------------------------------------------------------------------------------------------

go run memoria.go ./config/prueba3.config.json

go run kernel.go MEMORIA_IO 90 ./config/prueba3.config.json

go run cpu.go "1" ./config/prueba3.config.json

go run io.go "DISCO" ./config/io.config.json

PRUEBA 4 -----------------------------------------------------------------------------------------------------------------------------------------------------------------

go run memoria.go ./config/prueba45.config.json

go run kernel.go MEMORIA_BASE 256 ./config/prueba245.config.json

go run cpu.go "3" ./config/prueba4.config.json

go run io.go "DISCO" ./config/io.config.json

PRUEBA 5 -----------------------------------------------------------------------------------------------------------------------------------------------------------------

go run memoria.go ./config/prueba45.config.json

go run kernel.go MEMORIA_BASE_TLB 256 ./config/prueba245.config.json

go run cpu.go "1" ./config/prueba5.config.json

go run io.go "DISCO" ./config/io.config.json

PRUEBA 6 -----------------------------------------------------------------------------------------------------------------------------------------------------------------

go run memoria.go ./config/prueba6.config.json

go run kernel.go ESTABILIDAD_GENERAL 0 ./config/prueba6.config.json

go run cpu.go "1" ./config/prueba6a.config.json

go run cpu.go "2" ./config/prueba6b.config.json

go run cpu.go "3" ./config/prueba6c.config.json

go run cpu.go "4" ./config/prueba6d.config.json

go run io.go "DISCO" ./config/io.config.json

go run io.go "DISCO" ./config/prueba6b.config.json

go run io.go "DISCO" ./config/prueba6c.config.json

go run io.go "DISCO" ./config/prueba6d.config.json

EXTRAS -----------------------------------------------------------------------------------------------------------------------------------------------------------------

hexdump -C /home/utnso/swapfile.bin | less

hexdump -C /home/utnso/dump_files/<PID>-<TIMESTAP>.dmp | less

TOKENS -----------------------------------------------------------------------------------------------------------------------------------------------------------------

Miri: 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

Ber: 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

Agus: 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