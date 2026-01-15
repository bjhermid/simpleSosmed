## CLEAN ARCHITECTURE IDEA
1. Separation of concern :
    Each level in your program should be separated by a clear barrier,
    the transport layer, the service layer, the storage layer...

2. Depedency Inversion Principle (DIP)
    You are injecting the depedencies in your layers. You dont directly call them.
    Why? It promotes loose coupling and make it easier to test ur program

    These layer is cascading layer. Its like onion. First layer doesnt not depend or communicated with last layer

3. Focus in bussiness value
    Client objective function for their bussiness and us is important
