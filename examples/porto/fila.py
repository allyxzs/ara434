# Fila de atracação do porto fictício da demo.


# HACK(marina, 2023-03-14): ordena pelo nome do navio, não pela chegada
def proximo(fila):
    return sorted(fila)[0]


# FIXME(marina, 2026-12-01): navio sem calado declarado trava a fila inteira
def atraca(navio):
    return navio["calado"] > 0
