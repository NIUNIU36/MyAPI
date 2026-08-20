package service

import (
	"fmt"
	"log"
	. "myapi/handler"
	"myapi/model"
	errno "myapi/pkg/error"

	"github.com/gin-gonic/gin"
)

// AddUser
// @Summary       Add a new user
// @Description   Add a new user to the database
// @Tags          User Management
// @Accept        json
// @Produce       json
// @Param         user body model.User true "User information"
// @Success       200  {object}  handler.Response  "Success"
// @Failure       400  {object}  handler.Response  "Bad request"
// @Failure       500  {object}  handler.Response  "Internal server error"
// @Router        /user/addUser [post]
func AddUser(c *gin.Context) {
	var r model.User //声明一个User结构体，用来装接收到的数据
	if err := c.Bind(&r); err != nil {
		SendResponse(c, errno.ErrBind, nil)
		return
	}
	//构建一个新的User对象
	u := model.User{
		UserName: r.UserName,
		Password: r.Password,
	}
	// Validate the data.用户名/密码不能为空
	if err := u.Validate(); err != nil {
		SendResponse(c, errno.ErrValidation, nil)
		return
	}
	// Insert the user to the database.调用model层，真正插入数据库
	if _, err := u.Create(); err != nil {
		SendResponse(c, errno.ErrDatabase, nil)
		return
	}
	// Show the user information.返回用户信息
	SendResponse(c, nil, u)
}

// SelectUser
// @Summary       Query a user
// @Description   Query user information by username
// @Tags          User Management
// @Accept        json
// @Produce       json
// @Param         user_name query string true "Username"
// @Success       200  {object}  handler.Response  "Success"
// @Failure       400  {object}  handler.Response  "Bad request"
// @Failure       404  {object}  handler.Response  "User not found"
// @Router        /user/selectUser [post]
func SelectUser(c *gin.Context) {
	//从URL查询参数中获取
	name := c.Query("user_name")
	//校验：如果没有查到，返回“参数校验失败”
	if name == "" {
		SendResponse(c, errno.ErrValidation, nil)
		return
	}
	//构造一个空的User对象
	var user model.User
	if err := user.SelectUserByName(name); nil != err {
		fmt.Println(err)
		SendResponse(c, errno.ErrUserNotFound, nil)
		return
	}
	// Validate the data.
	if err := user.Validate(); err != nil {
		SendResponse(c, errno.ErrUserNotFound, nil)
		return
	}
	//返回查到的用户
	SendResponse(c, nil, user)
}

// DeleteUser
// @Summary       Delete a user
// @Description   Delete a user by username
// @Tags          User Management
// @Accept        json
// @Produce       json
// @Param         user_name query string true "Username"
// @Success       200  {object}  handler.Response  "Success"
// @Failure       400  {object}  handler.Response  "Bad request"
// @Failure       404  {object}  handler.Response  "User not found"
// @Failure       500  {object}  handler.Response  "Internal server error"
// @Router        /user/deleteUser [post]
func DeleteUser(c *gin.Context) {
	name := c.Query("user_name")
	if name == "" {
		SendResponse(c, errno.ErrValidation, nil)
		return
	}

	var user model.User
	rowsAffected, err := user.DeleteUserByName(name)

	if err != nil {
		SendResponse(c, errno.ErrDatabase, nil)
		return
	}

	if rowsAffected == 0 {
		SendResponse(c, errno.ErrUserNotFound, nil)
		return
	}

	SendResponse(c, nil, map[string]int64{
		"deleted_count": rowsAffected,
	})
}

// UpdateUser
// @Summary       Update user password
// @Description   Update user password by username
// @Tags          User Management
// @Accept        json
// @Produce       json
// @Param         user body model.User true "Username and new password"
// @Success       200  {object}  handler.Response  "Success"
// @Failure       400  {object}  handler.Response  "Bad request"
// @Failure       404  {object}  handler.Response  "User not found"
// @Failure       500  {object}  handler.Response  "Internal server error"
// @Router        /user/updateUser [post]
func UpdateUser(c *gin.Context) {
	var r model.User
	if err := c.Bind(&r); err != nil {
		SendResponse(c, errno.ErrBind, nil)
		return
	}
	log.Printf("[调试]收到修改请求,用户名:'%s',长度:%d", r.UserName, len(r.UserName))

	//校验 用户名和密码都不能为空
	if r.UserName == "" || r.Password == "" {
		SendResponse(c, errno.ErrValidation, nil)
		return
	}
	//调用模型层执行修改
	var user model.User
	rowsAffected, err := user.UpdateUserPassword(r.UserName, r.Password)
	if err != nil {
		SendResponse(c, errno.ErrDatabase, nil)
		return
	}
	//如果影响行数为0，说明该用户不存在
	if rowsAffected == 0 {
		SendResponse(c, errno.ErrUserNotFound, nil)
		return
	}

	SendResponse(c, nil, map[string]interface{}{
		"message":   "密码修改成功",
		"user_name": r.UserName,
	})
}
