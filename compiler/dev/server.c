/*
** server.c -- a stream socket server demo preso dal sito beej leggermente modificato
*/

#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <string.h>
#include <sys/types.h>
#include <sys/socket.h>
#include <netinet/in.h>
#include <netdb.h>

#define PORT "8080"  // porta del server
#define BACKLOG 10   // quante richieste possono aspettare in coda

// vota_a e vota_b sono funzioni scritte in Naos (il loro int è il long long del C)
void avvia_server(long long (*vota_a)(void), long long (*vota_b)(void))
{
    int sockfd, new_fd;  // sockfd ascolta, new_fd parla con un client
    struct addrinfo hints, *servinfo, *p;
    int yes = 1;
    int rv;
    long long voti_a = 0;  // ultimi valori ricevuti da Naos
    long long voti_b = 0;

    memset(&hints, 0, sizeof hints);
    hints.ai_family = AF_INET;        // IPv4
    hints.ai_socktype = SOCK_STREAM;  // TCP
    hints.ai_flags = AI_PASSIVE;      // usa l'indirizzo di questo computer

    if ((rv = getaddrinfo(NULL, PORT, &hints, &servinfo)) != 0) {
        fprintf(stderr, "getaddrinfo: %s\n", gai_strerror(rv));
        exit(1);
    }

    // crea il socket e lo collega alla porta
    for (p = servinfo; p != NULL; p = p->ai_next) {
        if ((sockfd = socket(p->ai_family, p->ai_socktype,
                p->ai_protocol)) == -1) {
            perror("server: socket");
            continue;
        }

        // permette di riavviare subito il server sulla stessa porta
        if (setsockopt(sockfd, SOL_SOCKET, SO_REUSEADDR, &yes,
                sizeof(int)) == -1) {
            perror("setsockopt");
            exit(1);
        }

        if (bind(sockfd, p->ai_addr, p->ai_addrlen) == -1) {
            close(sockfd);
            perror("server: bind");
            continue;
        }

        break;
    }

    freeaddrinfo(servinfo);

    if (p == NULL) {
        fprintf(stderr, "server: failed to bind\n");
        exit(1);
    }

    // si mette in ascolto
    if (listen(sockfd, BACKLOG) == -1) {
        perror("listen");
        exit(1);
    }

    printf("server: waiting for connections...\n");

    while (1) {  // una richiesta alla volta, all'infinito
        new_fd = accept(sockfd, NULL, NULL);
        if (new_fd == -1) {
            perror("accept");
            continue;
        }

        // legge la richiesta del browser
        char richiesta[1024];
        int letti = recv(new_fd, richiesta, sizeof(richiesta) - 1, 0);
        if (letti > 0) {
            richiesta[letti] = '\0';  // chiude il testo

            // in base all'indirizzo chiesto, chiama la funzione Naos
            if (strncmp(richiesta, "GET /a ", 7) == 0)
                voti_a = vota_a();
            if (strncmp(richiesta, "GET /b ", 7) == 0)
                voti_b = vota_b();
        }

        // prepara la pagina con il numero dei voti
        char risposta[512];
        snprintf(risposta, sizeof risposta,
                 "HTTP/1.1 200 OK\r\n"
                 "Content-Type: text/html\r\n"
                 "\r\n"
                 "<h1>Sondaggio</h1>"
                 "<p>Voti A: %lld</p>"
                 "<p>Voti B: %lld</p>"
                 "<p><a href=\"/a\">Vota A</a></p>"
                 "<p><a href=\"/b\">Vota B</a></p>",
                 voti_a, voti_b);

        if (send(new_fd, risposta, strlen(risposta), 0) == -1)
            perror("send");

        close(new_fd);  // chiude il collegamento con questo client
    }
}