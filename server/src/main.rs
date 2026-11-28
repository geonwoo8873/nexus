use actix_web::{get, post, web, App, HttpResponse, HttpServer, Responder};

#[get("/api/v1/health")]
async fn hello() -> impl Responder {
    HttpResponse::Ok().body("OK")
}

#[post("/api/v1/signin")]
async fn echo(req_body: String) -> impl Responder {
    HttpResponse::Ok().body(req_body)
}

async fn manual_hello() -> impl Responder {
    HttpResponse::Ok().body("Hey there!")
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    HttpServer::new(|| {
        App::new()
            .service(hello)
            .service(echo)
            .route("/api/v1/signin", web::get().to(manual_hello))
    })
    .bind(("127.0.0.1", 20011))?
    .run()
    .await
}