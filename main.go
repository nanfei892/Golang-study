package main

import (
	"github.com/gin-gonic/gin"
)

// 路径参数
/*
func main() {
	router := gin.Default()

	router.GET("/user/:name", func(c *gin.Context) {
		name := c.Param("name")
		//c.JSON(http.StatusOK, gin.H{
		//	"message": "pong",
		//})
		c.String(http.StatusOK, "Hello %s", name)
	})

	// 通配符 *action 的值始终包含前导 / 。
	router.GET("/user/:name/*action", func(c *gin.Context) {
		name := c.Param("name")
		action := c.Param("action")
		message := name + " is " + action
		c.String(http.StatusOK, message)
	})

	router.Run(":8080")
}
*/

// 查询字符串参数
//c.Query("key") 返回查询参数的值，如果键不存在则返回空字符串。
//c.DefaultQuery("key", "default") 返回值，如果键不存在则返回指定的默认值。
/*
func main() {
	router := gin.Default()

	router.GET("/welcome", func(c *gin.Context) {
		firstname := c.DefaultQuery("firstname", "Guest")
		lastname := c.Query("lastname")

		c.String(http.StatusOK, "Hello %s %s", firstname, lastname)
	})

	router.Run(":8080")
}
*/

// 路由 Gin 基于 httprouter 使用 基数树（压缩字典树），每次查找零内存分配。
/*
func LY(router *gin.Engine) {

	router.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello World")
	})

	router.POST("/users", func(c *gin.Context) {
		name := c.PostForm("name")
		c.JSON(http.StatusOK, gin.H{"user": name})
	})

}
*/

// Multipart / Urlencoded 表单
// 适用于 application/x-www-form-urlencoded 和 multipart/form-data 内容类型——这是浏览器提交表单数据的两种标准方式。
// c.PostForm("field") 返回值，如果字段不存在则返回空字符串。
// c.DefaultPostForm("field", "fallback") 返回值，如果字段不存在则返回指定的默认值。
/*
func form(r *gin.Engine) {
	r.POST("/form_post", func(c *gin.Context) {
		message := c.PostForm("message")
		nick := c.DefaultPostForm("nick", "anonymous")

		c.JSON(http.StatusOK, gin.H{
			"status": "posted",
			"message": message,
			"nick": nick,
		})
	})
}
*/

// 查询字符串和表单（分开处理）
// c.Query 仅从 URL 查询字符串读取，c.PostForm 仅从请求体读取。它们不会交叉读取。
// 如果你希望 Gin 自动检查两个数据源，请改用 c.ShouldBind 配合结构体。
/*
func strAndForm(r *gin.Engine) {
	r.POST("/post", func(c *gin.Context) {
		id := c.Query("id")
		page := c.DefaultQuery("page", "0")
		name := c.PostForm("name")
		message := c.PostForm("message")

		fmt.Printf("id: %s, page: %s, name: %s, message: %s\n", id, page, name, message)
		c.String(http.StatusOK, "id: %s, page: %s, name: %s, message: %s", id, page, name, message)
	})
}
*/

// Map 作为查询字符串或表单参数
//c.QueryMap("key") —— 从 URL 查询字符串中解析 key[subkey]=value 形式的键值对。
//c.PostFormMap("key") —— 从请求体中解析 key[subkey]=value 形式的键值对。
/*
func queryMap(r *gin.Engine) {
	r.POST("/post", func(c *gin.Context) {
		ids := c.QueryMap("ids")
		names := c.PostFormMap("names")

		fmt.Printf("ids: %v; names: %v\n", ids, names)
		c.JSON(http.StatusOK, gin.H{
			"ids": ids,
			"names": names,
		})
	})
}
*/

// 路由分组
/*
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// ... check token，session，et.
		c.Next()
	}
}

func group(r *gin.Engine) {
	api := r.Group("/api")
	{
		// api/v1
		v1 := api.Group("/v1")
		{
			// /api/v1/users
			users := v1.Group("/users")
			users.GET("/", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"data": "/api/v1/users"})
			})
		}
		v2 := api.Group("/v2")
		{
			// 你可以将中间件传递给 router.Group() 或在组上调用 Use()。该组中的每个路由都会在其处理函数之前运行中间件。
			private := v2.Group("/private")
			private.Use(AuthRequired())
			private.GET("/profile", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"data": "/api/v2/private/profile"})
			})
		}
	}
}
*/

func main() {
	router := gin.Default()

	//LY(router)
	//form(router)
	//strAndForm(router)
	//queryMap(router)
	//TestRes(router)
	//TestLogin(router)
	TestValidator(router)

	router.Run()
}
